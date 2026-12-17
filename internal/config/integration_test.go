package config

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIntegrationConfigSnapshot parses a real config file and compares every
// profile (desc, env, init-script) with a snapshot. it is skipped unless
// ENVP_INTEGRATION_CONFIG is set, so a private config never has to be in the
// repository. when the snapshot file doesn't exist yet it is written, so it can
// be recorded with one YAML library and checked with another.
//
//	ENVP_INTEGRATION_CONFIG=/path/config.yaml \
//	ENVP_INTEGRATION_SNAPSHOT=/path/snapshot.json \
//	go test ./internal/config -run TestIntegrationConfigSnapshot
func TestIntegrationConfigSnapshot(t *testing.T) {
	configPath := os.Getenv("ENVP_INTEGRATION_CONFIG")
	snapshotPath := os.Getenv("ENVP_INTEGRATION_SNAPSHOT")
	if configPath == "" || snapshotPath == "" {
		t.Skip("set ENVP_INTEGRATION_CONFIG and ENVP_INTEGRATION_SNAPSHOT to run")
	}

	cf, err := NewConfigFile(configPath)
	require.NoError(t, err)
	cfg, err := cf.Read()
	require.NoError(t, err)

	got := snapshot(t, cfg)

	if _, err := os.Stat(snapshotPath); os.IsNotExist(err) {
		b, _ := json.MarshalIndent(got, "", "  ")
		assert.NoError(t, os.WriteFile(snapshotPath, b, 0o600))
		t.Logf("wrote snapshot of %d profiles to %s", len(got.Profiles), snapshotPath)
		return
	}

	b, err := os.ReadFile(snapshotPath)
	assert.NoError(t, err)
	var want configSnapshot
	assert.NoError(t, json.Unmarshal(b, &want))

	assert.Equal(t, want.Default, got.Default, "default profile")
	assert.Equal(t, len(want.Profiles), len(got.Profiles), "number of profiles")
	for name, w := range want.Profiles {
		g, ok := got.Profiles[name]
		if !assert.True(t, ok, "profile %s is missing", name) {
			continue
		}
		// compare without printing values: the config may hold private data
		assert.True(t, w.Desc == g.Desc, "desc of %s differs", name)
		assert.True(t, w.InitScript == g.InitScript, "init-script of %s differs", name)
		assert.True(t, fmt.Sprint(w.Env) == fmt.Sprint(g.Env), "env of %s differs", name)
	}
	t.Logf("compared %d profiles", len(want.Profiles))
}

type profileSnapshot struct {
	Desc       string
	Env        []string
	InitScript string
}

type configSnapshot struct {
	Default  string
	Profiles map[string]profileSnapshot
}

func snapshot(t *testing.T, cfg *Config) configSnapshot {
	t.Helper()
	s := configSnapshot{Default: cfg.Default, Profiles: map[string]profileSnapshot{}}
	for _, name := range cfg.ProfileNames() {
		p, err := cfg.Profile(name)
		assert.NoError(t, err)
		s.Profiles[name] = profileSnapshot{
			Desc:       p.Desc,
			Env:        p.Env.Strings(),
			InitScript: fmt.Sprintf("%#v", p.InitScript),
		}
	}
	return s
}
