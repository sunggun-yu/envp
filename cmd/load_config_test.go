package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/sunggun-yu/envp/internal/config"
)

// withConfigGlobals restores the package state loadConfig reads and writes
func withConfigGlobals(t *testing.T) {
	flag, env, name, file := configFlag, envConfig, configFileName, configFile
	t.Cleanup(func() {
		configFlag, envConfig, configFileName, configFile = flag, env, name, file
		os.Unsetenv(config.EnvConfigKey)
	})
}

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "config.yaml")
	assert.NoError(t, os.WriteFile(existing, []byte("profiles: {}\n"), 0o600))
	missing := filepath.Join(dir, "taem.yaml")
	xdgConfig := filepath.Join(dir, "envp", "config.yaml")
	assert.NoError(t, os.MkdirAll(filepath.Dir(xdgConfig), 0o755))
	assert.NoError(t, os.WriteFile(xdgConfig, []byte("profiles: {}\n"), 0o600))

	tests := []struct {
		name     string
		flag     string
		env      string
		fallback string
		xdg      string
		wantPath string
		wantErr  string
	}{
		{name: "flag", flag: existing, wantPath: existing},
		{name: "ENVP_CONFIG", env: existing, wantPath: existing},
		{name: "missing flag path", flag: missing, wantErr: "config file " + missing + " does not exist"},
		{name: "missing ENVP_CONFIG path", env: missing, wantErr: "config file " + missing + " does not exist"},
		{name: "default lookup reads XDG_CONFIG_HOME", xdg: dir,
			wantPath: xdgConfig},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			withConfigGlobals(t)
			configFlag, envConfig, configFileName = tt.flag, tt.env, tt.fallback
			t.Setenv("XDG_CONFIG_HOME", tt.xdg)
			t.Setenv("HOME", t.TempDir()) // never touch the real ~/.config

			err := loadConfig()
			if tt.wantErr != "" {
				assert.EqualError(t, err, tt.wantErr)
				assert.NoFileExists(t, missing)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.wantPath, configFile.Name())
			assert.Equal(t, tt.wantPath, os.Getenv(config.EnvConfigKey))
		})
	}
}
