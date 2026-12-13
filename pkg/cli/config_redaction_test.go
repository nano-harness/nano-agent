package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nano-harness/nano-agent/pkg/config"
)

func setTestGlobalConfig(t *testing.T, cfg *config.Config) {
	t.Helper()
	previous := config.Get()
	config.SetGlobalConfig(cfg)
	t.Cleanup(func() { config.SetGlobalConfig(previous) })
}

func assertCanariesAbsent(t *testing.T, output string, canaries ...string) {
	t.Helper()
	for _, canary := range canaries {
		if strings.Contains(output, canary) {
			t.Fatalf("output contains fake secret canary %q", canary)
		}
	}
}

func TestConfigShowEffectiveRedactsRecursivelyUnlessShowSecrets(t *testing.T) {
	canaries := []string{
		"fake-root-api-key-canary",
		"fake-memory-api-key-canary",
		"fake-mcp-client-secret-canary",
		"fake-mcp-header-canary",
		"fake-image-api-key-canary",
		"fake-web-search-key-canary",
		"fake-nested-token-canary",
	}
	cfg := config.DefaultConfig()
	cfg.APIKey = canaries[0]
	cfg.Model = "visible-test-model"
	cfg.Memory = &config.MemoryConfig{APIKey: canaries[1]}
	cfg.MCP = &config.MCPConfig{
		Servers: []config.MCPServerConfig{{
			Name:    "visible-mcp-server",
			Headers: map[string]string{"X-Fake-Test": canaries[3]},
			OAuth:   &config.MCPOAuthConfig{ClientSecret: canaries[2]},
		}},
	}
	cfg.ImageGenerator = &config.ImageGeneratorConfig{
		Providers: []config.ImageGeneratorProviderConfig{{
			Provider: "visible-provider",
			APIKey:   canaries[4],
			Config: map[string]interface{}{
				"nested": []interface{}{map[string]interface{}{"api_token": canaries[6]}},
			},
		}},
	}
	cfg.WebSearchAPIKeys.Serper = canaries[5]
	setTestGlobalConfig(t, cfg)

	configCmd := NewConfigCommand()
	showCmd, _, err := configCmd.Find([]string{"show"})
	if err != nil {
		t.Fatal(err)
	}
	if err := showCmd.Flags().Set("effective", "true"); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	showCmd.SetOut(&output)
	showCmd.Run(showCmd, nil)

	redacted := output.String()
	assertCanariesAbsent(t, redacted, canaries...)
	for _, visible := range []string{"visible-test-model", "visible-mcp-server", "visible-provider", redactedConfigValue} {
		if !strings.Contains(redacted, visible) {
			t.Errorf("redacted output does not contain %q", visible)
		}
	}
	if cfg.APIKey != canaries[0] || cfg.Memory.APIKey != canaries[1] {
		t.Fatal("redaction mutated the in-memory configuration")
	}

	if err := showCmd.Flags().Set("show-secrets", "true"); err != nil {
		t.Fatal(err)
	}
	output.Reset()
	showCmd.Run(showCmd, nil)
	for _, canary := range canaries {
		if !strings.Contains(output.String(), canary) {
			t.Errorf("--show-secrets output does not contain fake canary %q", canary)
		}
	}
}

func TestDaemonConfigShowRedactsUnlessShowSecrets(t *testing.T) {
	const canary = "fake-daemon-show-api-key-canary"
	setTestGlobalConfig(t, &config.Config{Daemon: &config.DaemonConfig{APIKey: canary, Host: "127.0.0.1"}})

	configCmd := newDaemonConfigCommand()
	showCmd, _, err := configCmd.Find([]string{"show"})
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	showCmd.SetOut(&output)
	if err := showCmd.RunE(showCmd, nil); err != nil {
		t.Fatal(err)
	}
	assertCanariesAbsent(t, output.String(), canary)
	if !strings.Contains(output.String(), redactedConfigValue) {
		t.Fatal("daemon config output is not redacted")
	}

	if err := showCmd.Flags().Set("show-secrets", "true"); err != nil {
		t.Fatal(err)
	}
	output.Reset()
	if err := showCmd.RunE(showCmd, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), canary) {
		t.Fatal("daemon --show-secrets output does not contain fake canary")
	}
}

func TestConfigSetDoesNotEchoSecret(t *testing.T) {
	const canary = "fake-config-set-api-key-canary"
	t.Chdir(t.TempDir())
	configCmd := NewConfigCommand()
	setCmd, _, err := configCmd.Find([]string{"set"})
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	setCmd.SetOut(&output)
	if err := setCmd.RunE(setCmd, []string{"mcp.auth_tokens", canary}); err != nil {
		t.Fatal(err)
	}
	assertCanariesAbsent(t, output.String(), canary)
	if !strings.Contains(output.String(), redactedConfigValue) {
		t.Fatal("config set did not report a redacted value")
	}
	stored, err := os.ReadFile(filepath.Join(".nano", "nano.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stored), canary) {
		t.Fatal("fake value was not persisted to the temporary config")
	}
}

func TestDaemonConfigSetDoesNotEchoSecret(t *testing.T) {
	const canary = "fake-daemon-set-api-key-canary"
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	setTestGlobalConfig(t, &config.Config{Daemon: &config.DaemonConfig{Host: "127.0.0.1"}})

	configCmd := newDaemonConfigCommand()
	setCmd, _, err := configCmd.Find([]string{"set"})
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	setCmd.SetOut(&output)
	if err := setCmd.RunE(setCmd, []string{"api_key", canary}); err != nil {
		t.Fatal(err)
	}
	assertCanariesAbsent(t, output.String(), canary)
	if !strings.Contains(output.String(), redactedConfigValue) {
		t.Fatal("daemon config set did not report a redacted value")
	}
}

func TestACPSetupDoesNotEchoExistingAPIKey(t *testing.T) {
	const canary = "fake-acp-existing-api-key-canary"
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	nanoDir := filepath.Join(home, ".nano")
	if err := os.MkdirAll(nanoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	envFile := filepath.Join(nanoDir, ".env")
	initial := "NANO_API_KEY=" + canary + "\nNANO_BASE_URL=https://example.invalid/v1\nNANO_MODEL=fake-model\n"
	if err := os.WriteFile(envFile, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	if err := runACPSetupWithIO(strings.NewReader("\n\n\n"), &output); err != nil {
		t.Fatal(err)
	}
	assertCanariesAbsent(t, output.String(), canary)
	if !strings.Contains(output.String(), "[configured]") {
		t.Fatal("ACP setup did not indicate an existing API key without displaying it")
	}
	stored, err := os.ReadFile(envFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stored), canary) {
		t.Fatal("ACP setup did not preserve the fake existing API key")
	}
}
