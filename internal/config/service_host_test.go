package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jtdowney/tsbridge/internal/config"
)

const (
	serviceHostAuthKey = `auth_key = "test-key"
service_host = "tsbridge"`
	serviceHostOAuth = `oauth_client_id = "id"
oauth_client_secret = "secret"
service_host = "tsbridge"`
)

// loadServiceHostConfig loads a config with the given [tailscale] settings
// and one service made of the given settings.
func loadServiceHostConfig(t *testing.T, tailscale, service string) (*config.Config, error) {
	t.Helper()
	content := "[tailscale]\n" + tailscale + `

[[services]]
backend_addr = "localhost:8080"
` + service + "\n"

	path := filepath.Join(t.TempDir(), "tsbridge.toml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return config.Load(path)
}

func TestServiceHost(t *testing.T) {
	t.Run("is loaded", func(t *testing.T) {
		cfg, err := loadServiceHostConfig(t, serviceHostAuthKey, `name = "app"`)
		require.NoError(t, err)
		assert.Equal(t, "tsbridge", cfg.Tailscale.ServiceHost)
		assert.Contains(t, cfg.Tailscale.String(), "ServiceHost: tsbridge")
	})

	t.Run("is off by default", func(t *testing.T) {
		cfg, err := loadServiceHostConfig(t, `auth_key = "test-key"`, `name = "my_app"
funnel_enabled = true
whois_enabled = true`)
		require.NoError(t, err)
		assert.Empty(t, cfg.Tailscale.ServiceHost)
	})

	t.Run("rejects an invalid hostname", func(t *testing.T) {
		_, err := loadServiceHostConfig(t, `auth_key = "test-key"
service_host = "bad host!"`, `name = "app"`)
		require.ErrorContains(t, err, "invalid service_host")
	})

	t.Run("needs default_tags with OAuth", func(t *testing.T) {
		service := `name = "app"
tags = ["tag:web"]`

		_, err := loadServiceHostConfig(t, serviceHostOAuth, service)
		require.ErrorContains(t, err, "default_tags is required")

		_, err = loadServiceHostConfig(t, serviceHostOAuth+"\n"+`default_tags = ["tag:tsbridge"]`, service)
		require.NoError(t, err)
	})

	t.Run("rejects funnel", func(t *testing.T) {
		_, err := loadServiceHostConfig(t, serviceHostAuthKey, `name = "app"
funnel_enabled = true`)
		require.ErrorContains(t, err, "funnel_enabled is not supported")
	})

	t.Run("rejects whois", func(t *testing.T) {
		_, err := loadServiceHostConfig(t, serviceHostAuthKey, `name = "app"
whois_enabled = true`)
		require.ErrorContains(t, err, "whois_enabled is not needed")
	})

	t.Run("rejects a service name that is not a DNS label", func(t *testing.T) {
		_, err := loadServiceHostConfig(t, serviceHostAuthKey, `name = "my_app"`)
		require.ErrorContains(t, err, "service name must be a DNS label")
	})
}
