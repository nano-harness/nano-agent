package sandbox

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/nano-harness/nano-agent/pkg/config"
)

func setFakeHome(t *testing.T, home string) {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
}

func writeFakeConfig(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("fake-non-secret-test-data"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestPathCheckerDefaultBlockedDirsUseNormalizedHome(t *testing.T) {
	home := t.TempDir()
	setFakeHome(t, home)

	blocked := []string{
		filepath.Join(home, ".ssh", "config"),
		filepath.Join(home, ".aws", "config"),
	}
	allowed := []string{
		filepath.Join(home, ".ssh-backup", "config"),
		filepath.Join(home, ".awsome", "config"),
		filepath.Join(home, ".sshconfig"),
	}
	for _, path := range append(append([]string(nil), blocked...), allowed...) {
		writeFakeConfig(t, path)
	}

	for _, enabled := range []bool{true, false} {
		checker := NewPathChecker(&config.SandboxConfig{Enabled: enabled})
		for _, path := range blocked {
			if err := checker.Check(path, OpRead); err == nil {
				t.Errorf("enabled=%v: protected HOME path %q was allowed", enabled, path)
			}
		}
		for _, path := range allowed {
			if err := checker.Check(path, OpRead); err != nil {
				t.Errorf("enabled=%v: similar-prefix path %q was blocked: %v", enabled, path, err)
			}
		}
	}
}

func TestPathCheckerDefaultBlockedDirsResolveSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require additional privileges on Windows")
	}
	home := t.TempDir()
	target := filepath.Join(home, ".ssh", "config")
	writeFakeConfig(t, target)
	setFakeHome(t, home)

	alias := filepath.Join(t.TempDir(), "ssh-alias")
	if err := os.Symlink(filepath.Join(home, ".ssh"), alias); err != nil {
		t.Fatal(err)
	}
	for _, enabled := range []bool{true, false} {
		checker := NewPathChecker(&config.SandboxConfig{Enabled: enabled})
		if err := checker.Check(filepath.Join(alias, "config"), OpRead); err == nil {
			t.Errorf("enabled=%v: symlink to protected HOME directory was allowed", enabled)
		}
	}
}

func TestPathCheckerDefaultBlockedDirsResolveHomeSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require additional privileges on Windows")
	}
	realHome := t.TempDir()
	target := filepath.Join(realHome, ".aws", "config")
	writeFakeConfig(t, target)
	homeAlias := filepath.Join(t.TempDir(), "home-alias")
	if err := os.Symlink(realHome, homeAlias); err != nil {
		t.Fatal(err)
	}
	setFakeHome(t, homeAlias)

	checker := NewPathChecker(&config.SandboxConfig{Enabled: false})
	for _, path := range []string{target, filepath.Join(homeAlias, ".aws", "config")} {
		if err := checker.Check(path, OpRead); err == nil {
			t.Errorf("protected path through HOME symlink %q was allowed", path)
		}
	}
}

func TestPathWithinDirUsesPathSegmentBoundaries(t *testing.T) {
	base := t.TempDir()
	protected := filepath.Join(base, ".ssh")
	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "exact directory", path: protected, want: true},
		{name: "child", path: filepath.Join(protected, "config"), want: true},
		{name: "nested child", path: filepath.Join(protected, "nested", "config"), want: true},
		{name: "similar prefix", path: filepath.Join(base, ".ssh-backup", "config"), want: false},
		{name: "parent", path: base, want: false},
		{name: "sibling", path: filepath.Join(base, "other"), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pathWithinDir(tt.path, protected); got != tt.want {
				t.Fatalf("pathWithinDir(%q, %q) = %v, want %v", tt.path, protected, got, tt.want)
			}
		})
	}
}
