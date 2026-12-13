package system

import (
	"context"
	"errors"
	goruntime "runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nano-harness/nano-agent/pkg/sandbox"
)

type recordingSandboxRuntime struct {
	mu           sync.Mutex
	requests     []sandbox.SandboxRequest
	cleanupCount int
	prepareErr   error
}

func (r *recordingSandboxRuntime) PrepareCommand(_ context.Context, req sandbox.SandboxRequest) (*sandbox.SandboxEnvironment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.prepareErr != nil {
		return nil, r.prepareErr
	}
	req.Env = append([]string(nil), req.Env...)
	r.requests = append(r.requests, req)
	return &sandbox.SandboxEnvironment{
		Backend:       sandbox.BackendNone,
		BackendDetail: "recording",
		Command:       req.Command,
		Args:          append([]string(nil), req.Args...),
		WorkingDir:    req.WorkingDir,
		Metadata:      req.Metadata,
	}, nil
}

func (r *recordingSandboxRuntime) Cleanup(_ context.Context, _ *sandbox.SandboxEnvironment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cleanupCount++
	return nil
}

func (r *recordingSandboxRuntime) snapshot() ([]sandbox.SandboxRequest, int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	requests := append([]sandbox.SandboxRequest(nil), r.requests...)
	return requests, r.cleanupCount
}

func waitForBackgroundCleanup(t *testing.T, task *BackgroundTask) {
	t.Helper()
	select {
	case <-task.waitDone:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for background task cleanup")
	}
}

func waitForSandboxCleanupCount(t *testing.T, runtime *recordingSandboxRuntime, want int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		_, got := runtime.snapshot()
		if got == want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	_, got := runtime.snapshot()
	t.Fatalf("sandbox cleanup count = %d, want %d", got, want)
}

func requireFilteredBackgroundEnv(t *testing.T, requests []sandbox.SandboxRequest, canaries ...string) {
	t.Helper()
	if len(requests) == 0 {
		t.Fatal("sandbox PrepareCommand was not called")
	}
	for _, req := range requests {
		joined := strings.Join(req.Env, "\n")
		for _, canary := range canaries {
			if strings.Contains(joined, canary) {
				t.Fatal("background sandbox request contains a fake secret canary")
			}
		}
	}
}

func TestShellToolExplicitBackgroundUsesSandboxAndFilteredEnvironment(t *testing.T) {
	if goruntime.GOOS == "windows" {
		t.Skip("test uses POSIX shell syntax")
	}
	const inheritedCanary = "fake-inherited-background-secret"
	const explicitCanary = "fake-explicit-background-secret"
	t.Setenv("OPENAI_API_KEY", inheritedCanary)
	t.Setenv("NANO_BACKGROUND_VISIBLE", "visible-value")

	workdir := t.TempDir()
	manager := NewBackgroundTaskManager(t.TempDir())
	runtime := &recordingSandboxRuntime{}
	tool := NewShellToolWithBgManager(workdir, nil, nil, manager)
	tool.sandboxRuntime = runtime

	result, err := tool.Execute(context.Background(), map[string]interface{}{
		"command":       `printf 'visible=%s secret=%s\n' "$NANO_BACKGROUND_VISIBLE" "$OPENAI_API_KEY"`,
		"environment":   "OPENAI_API_KEY=" + explicitCanary,
		"is_background": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Success {
		t.Fatalf("explicit background execution failed: %s", result.Error)
	}
	taskID, _ := result.Metadata["task_id"].(string)
	task, ok := manager.Get(taskID)
	if !ok {
		t.Fatal("background task was not registered")
	}
	waitForBackgroundCleanup(t, task)

	output, _, status, err := manager.ReadOutput(taskID, 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if status != BgStatusCompleted {
		t.Fatalf("background status = %s, want completed", status)
	}
	if !strings.Contains(output, "visible=visible-value secret=") {
		t.Fatalf("unexpected background output: %q", output)
	}
	if strings.Contains(output, inheritedCanary) || strings.Contains(output, explicitCanary) {
		t.Fatal("background output contains a fake secret canary")
	}

	requests, cleanups := runtime.snapshot()
	requireFilteredBackgroundEnv(t, requests, inheritedCanary, explicitCanary)
	if !envSliceHas(requests[0].Env, "NANO_BACKGROUND_VISIBLE") {
		t.Fatal("non-sensitive environment variable was not propagated")
	}
	if cleanups != 1 {
		t.Fatalf("sandbox cleanup count = %d, want 1", cleanups)
	}
}

func TestShellToolAutoBackgroundUsesSandboxAndCleansUpOnKill(t *testing.T) {
	if goruntime.GOOS == "windows" {
		t.Skip("test uses POSIX sleep")
	}
	const canary = "fake-auto-background-secret"
	t.Setenv("OPENAI_API_KEY", canary)

	workdir := t.TempDir()
	manager := NewBackgroundTaskManager(t.TempDir())
	runtime := &recordingSandboxRuntime{}
	tool := NewShellToolWithBgManager(workdir, nil, nil, manager)
	tool.sandboxRuntime = runtime

	result, err := tool.executeWithAutoBackground(context.Background(), "sleep 60", workdir, 20*time.Millisecond, true, "", "auto background test")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Success || result.Metadata["auto_backgrounded"] != true {
		t.Fatalf("command was not converted to a background task: %#v", result)
	}
	taskID, _ := result.Metadata["task_id"].(string)
	if err := manager.Kill(taskID); err != nil {
		t.Fatal(err)
	}
	waitForSandboxCleanupCount(t, runtime, 2)

	requests, cleanups := runtime.snapshot()
	if len(requests) != 2 {
		t.Fatalf("PrepareCommand calls = %d, want synchronous and background calls", len(requests))
	}
	requireFilteredBackgroundEnv(t, requests, canary)
	if cleanups != 2 {
		t.Fatalf("sandbox cleanup count = %d, want 2", cleanups)
	}
}

func TestBackgroundTaskManagerShutdownRunsSandboxCleanup(t *testing.T) {
	if goruntime.GOOS == "windows" {
		t.Skip("test uses POSIX sleep")
	}
	workdir := t.TempDir()
	manager := NewBackgroundTaskManager(t.TempDir())
	runtime := &recordingSandboxRuntime{}
	tool := NewShellToolWithBgManager(workdir, nil, nil, manager)
	tool.sandboxRuntime = runtime

	result, err := tool.Execute(context.Background(), map[string]interface{}{
		"command":       "sleep 60",
		"is_background": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Success {
		t.Fatalf("background execution failed: %s", result.Error)
	}
	if err := manager.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	_, cleanups := runtime.snapshot()
	if cleanups != 1 {
		t.Fatalf("sandbox cleanup count = %d, want 1", cleanups)
	}
}

func TestShellToolBackgroundSandboxPrepareFailureIsFailClosed(t *testing.T) {
	workdir := t.TempDir()
	manager := NewBackgroundTaskManager(t.TempDir())
	runtime := &recordingSandboxRuntime{prepareErr: errors.New("fake sandbox preparation failure")}
	tool := NewShellToolWithBgManager(workdir, nil, nil, manager)
	tool.sandboxRuntime = runtime

	result, err := tool.Execute(context.Background(), map[string]interface{}{
		"command":       "echo must-not-run",
		"is_background": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Success {
		t.Fatal("background command succeeded despite sandbox preparation failure")
	}
	if tasks := manager.List(""); len(tasks) != 0 {
		t.Fatalf("failed preparation registered %d background tasks", len(tasks))
	}
	_, cleanups := runtime.snapshot()
	if cleanups != 0 {
		t.Fatalf("Cleanup called %d times without a prepared environment", cleanups)
	}
}
