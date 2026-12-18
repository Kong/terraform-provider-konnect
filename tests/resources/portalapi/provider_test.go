package portalapi

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kong/terraform-provider-konnect/v3/tests/internal/acc"
)

// Shared provider setup, see tests/internal/acc.
var (
	providerFactory       = acc.ProviderFactory
	providerConfigUs      = acc.ProviderConfigUs
	providerConfigFromEnv = acc.ProviderConfigFromEnv
)

// configUsWithStepDir joins providerConfigUs with a step directory's .tf files.
// Setting both Config and ConfigDirectory drops Config, so the US server_url is
// lost and calls hit the global URL. Regional-only resources like auth servers
// need the US URL.
func configUsWithStepDir(t *testing.T, dir string) string {
	t.Helper()

	files, err := filepath.Glob(filepath.Join("testdata", dir, "*.tf"))
	if err != nil {
		t.Fatalf("listing step config directory %s: %s", dir, err)
	}
	if len(files) == 0 {
		t.Fatalf("no .tf files in testdata/%s", dir)
	}

	var cfg string
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("reading %s: %s", file, err)
		}
		cfg += string(content) + "\n"
	}

	return providerConfigUs + cfg
}
