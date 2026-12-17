package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nano-harness/nano-agent/pkg/config"
)

func TestConfigValidateReturnsErrorForMissingRequiredFields(t *testing.T) {
	previous := config.Get()
	t.Cleanup(func() { config.SetGlobalConfig(previous) })

	tests := []struct {
		name    string
		config  *config.Config
		wantErr bool
	}{
		{name: "missing", config: nil, wantErr: true},
		{name: "missing api key", config: &config.Config{Model: "test-model"}, wantErr: true},
		{name: "missing model", config: &config.Config{APIKey: "fake-key"}, wantErr: true},
		{name: "valid", config: &config.Config{APIKey: "fake-key", Model: "test-model"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config.SetGlobalConfig(tt.config)
			cmd, _, err := NewConfigCommand().Find([]string{"validate"})
			if err != nil {
				t.Fatal(err)
			}
			err = cmd.RunE(cmd, nil)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validate error = %v, wantErr=%t", err, tt.wantErr)
			}
		})
	}
}

func TestACPSetupUserEnvironmentCanBeLoaded(t *testing.T) {
	home := t.TempDir()
	work := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, key := range []string{
		"NANO_API_KEY", "NANO_BASE_URL", "NANO_MODEL",
		"API_KEY", "BASE_URL", "MODEL", "NANO_CONFIG_FILE", "NANO_USER_CONFIG",
	} {
		t.Setenv(key, "")
	}
	previousWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(work); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(previousWD) })
	previous := config.Get()
	t.Cleanup(func() { config.SetGlobalConfig(previous) })

	input := strings.NewReader("fake-acp-key\nhttps://example.invalid/v1\nfake-acp-model\n")
	if err := runACPSetupWithIO(input, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, ".nano", ".env")); err != nil {
		t.Fatalf("ACP setup did not write user environment: %v", err)
	}
	cfg, err := config.LoadConfig("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKey != "fake-acp-key" || cfg.BaseURL != "https://example.invalid/v1" || cfg.Model != "fake-acp-model" {
		t.Fatalf("loaded config does not match ACP setup: api_key_set=%t base_url=%q model=%q", cfg.APIKey != "", cfg.BaseURL, cfg.Model)
	}
}
