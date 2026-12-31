package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApplySnippet(t *testing.T) {
	const baseWithAnchors = `# yaml-language-server: $schema=https://raw.githubusercontent.com/sunggun-yu/envp/main/schema/config.schema.json
# shared anchors
commons:
  proxy: &proxy
    name: HTTPS_PROXY
    value: http://proxy:3128
  login: &login |
    echo login
profiles:
  existing:
    desc: old desc
    env:
      - name: KEEP
        value: keep
      - <<: *proxy
    init-script:
      - run: echo old
`

	t.Run("adds single profile body preserving anchors, comments, and modeline", func(t *testing.T) {
		snippet := `desc: dev profile
env:
  - <<: *proxy
  - name: FOO
    value: bar
init-script:
  - run: *login
`
		got, err := ApplySnippet([]byte(baseWithAnchors), []byte(snippet), "dev", AddModeCreate)
		require.NoError(t, err)
		s := string(got)
		assert.Contains(t, s, "# yaml-language-server:")
		assert.Contains(t, s, "# shared anchors")
		assert.Contains(t, s, "proxy: &proxy")
		assert.Contains(t, s, "*proxy")
		assert.Contains(t, s, "*login")

		// Verify round-trip Config decoding.
		cfg := readTempConfig(t, got)
		p, err := cfg.Profile("dev")
		require.NoError(t, err)
		assert.Equal(t, "dev profile", p.Desc)
		assert.Equal(t, Envs{{Name: "HTTPS_PROXY", Value: "http://proxy:3128"}, {Name: "FOO", Value: "bar"}}, p.Env)
		assert.Equal(t, []string{"echo login\n"}, p.InitScripts())
	})

	t.Run("rejects alias pointing to undefined anchor", func(t *testing.T) {
		snippet := `env:
  - <<: *missing
`
		_, err := ApplySnippet([]byte(baseWithAnchors), []byte(snippet), "dev", AddModeCreate)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "*missing")
	})

	t.Run("rejects alias pointing to snippet-local anchor not in file", func(t *testing.T) {
		snippet := `env:
  - &local
    name: FOO
    value: bar
  - *local
`
		_, err := ApplySnippet([]byte(baseWithAnchors), []byte(snippet), "dev", AddModeCreate)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "*local")
	})

	t.Run("fails if profile exists without merge or replace", func(t *testing.T) {
		snippet := "desc: new\nenv:\n  - name: A\n    value: '1'\n"
		_, err := ApplySnippet([]byte(baseWithAnchors), []byte(snippet), "existing", AddModeCreate)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "--merge")
		assert.Contains(t, err.Error(), "--replace")
	})

	t.Run("merge updates desc, init-script, and env by name keeping untouched entries", func(t *testing.T) {
		snippet := `desc: updated desc
env:
  - name: HTTPS_PROXY
    value: http://override:8080
  - name: ADDED
    value: ok
`
		got, err := ApplySnippet([]byte(baseWithAnchors), []byte(snippet), "existing", AddModeMerge)
		require.NoError(t, err)

		cfg := readTempConfig(t, got)
		p, err := cfg.Profile("existing")
		require.NoError(t, err)
		assert.Equal(t, "updated desc", p.Desc)
		assert.Equal(t, Envs{
			{Name: "KEEP", Value: "keep"},
			{Name: "HTTPS_PROXY", Value: "http://override:8080"},
			{Name: "ADDED", Value: "ok"},
		}, p.Env)
		assert.Equal(t, []string{"echo old"}, p.InitScripts())
	})

	t.Run("replace overwrites existing profile", func(t *testing.T) {
		snippet := `desc: replaced
env:
  - name: ONLY
    value: '1'
`
		got, err := ApplySnippet([]byte(baseWithAnchors), []byte(snippet), "existing", AddModeReplace)
		require.NoError(t, err)

		cfg := readTempConfig(t, got)
		p, err := cfg.Profile("existing")
		require.NoError(t, err)
		assert.Equal(t, "replaced", p.Desc)
		assert.Equal(t, Envs{{Name: "ONLY", Value: "1"}}, p.Env)
		assert.Empty(t, p.InitScripts())
	})

	t.Run("imports profiles map without positional profile name", func(t *testing.T) {
		snippet := `profiles:
  alpha:
    env:
      - name: A
        value: '1'
  beta:
    env:
      - name: B
        value: '2'
`
		got, err := ApplySnippet([]byte("profiles: {}\n"), []byte(snippet), "", AddModeCreate)
		require.NoError(t, err)

		cfg := readTempConfig(t, got)
		assert.Equal(t, []string{"alpha", "beta"}, cfg.ProfileNames())
	})

	t.Run("extracts single profile from profiles map when name given", func(t *testing.T) {
		snippet := `profiles:
  alpha:
    env:
      - name: A
        value: '1'
  beta:
    env:
      - name: B
        value: '2'
`
		got, err := ApplySnippet([]byte("profiles: {}\n"), []byte(snippet), "beta", AddModeCreate)
		require.NoError(t, err)

		cfg := readTempConfig(t, got)
		assert.Equal(t, []string{"beta"}, cfg.ProfileNames())
	})

	t.Run("errors when named profile is missing from profiles map", func(t *testing.T) {
		snippet := `profiles:
  alpha:
    env:
      - name: A
        value: '1'
`
		_, err := ApplySnippet([]byte("profiles: {}\n"), []byte(snippet), "missing", AddModeCreate)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "missing")
	})

	t.Run("adds nested dot-notation profile and preserves sibling", func(t *testing.T) {
		existing := `profiles:
  eks:
    dev:
      env:
        - name: ENV
          value: dev
`
		snippet := `env:
  - name: ENV
    value: prod
`
		got, err := ApplySnippet([]byte(existing), []byte(snippet), "eks.prod", AddModeCreate)
		require.NoError(t, err)

		cfg := readTempConfig(t, got)
		assert.Equal(t, []string{"eks.dev", "eks.prod"}, cfg.ProfileNames())
	})

	t.Run("handles empty config and missing profiles key", func(t *testing.T) {
		snippet := "env:\n  - name: FOO\n    value: bar\n"
		for _, base := range []string{"", "profiles:\n", "profiles: {}\n", "default: dev\n"} {
			got, err := ApplySnippet([]byte(base), []byte(snippet), "dev", AddModeCreate)
			require.NoError(t, err, "base=%q", base)
			cfg := readTempConfig(t, got)
			p, err := cfg.Profile("dev")
			require.NoError(t, err, "base=%q", base)
			assert.Equal(t, Envs{{Name: "FOO", Value: "bar"}}, p.Env)
		}
	})

	t.Run("preserves top-level keys after profiles block", func(t *testing.T) {
		base := `profiles:
  a:
    env:
      - name: A
        value: '1'
x-extra:
  note: keep me
`
		snippet := "env:\n  - name: B\n    value: '2'\n"
		got, err := ApplySnippet([]byte(base), []byte(snippet), "b", AddModeCreate)
		require.NoError(t, err)
		assert.Contains(t, string(got), "x-extra:")
		assert.Contains(t, string(got), "note: keep me")
	})

	t.Run("preserves profile key containing colon", func(t *testing.T) {
		snippet := "desc: colon\nenv:\n  - name: A\n    value: '1'\n"
		got, err := ApplySnippet([]byte("profiles: {}\n"), []byte(snippet), "foo:bar", AddModeCreate)
		require.NoError(t, err)

		cfg := readTempConfig(t, got)
		p, err := cfg.Profile("foo:bar")
		require.NoError(t, err)
		assert.Equal(t, "colon", p.Desc)
		_, err = cfg.Profile("foo")
		assert.Error(t, err)
	})

	t.Run("preserves column-0 comment inside profiles without duplicating entries", func(t *testing.T) {
		base := `profiles:
  a:
    desc: first
# comment about b
  b:
    desc: second
`
		snippet := "desc: third\n"
		got, err := ApplySnippet([]byte(base), []byte(snippet), "c", AddModeCreate)
		require.NoError(t, err)
		s := string(got)
		assert.Contains(t, s, "# comment about b")
		assert.Equal(t, 1, strings.Count(s, "desc: second"))

		cfg := readTempConfig(t, got)
		for name, desc := range map[string]string{"a": "first", "b": "second", "c": "third"} {
			p, err := cfg.Profile(name)
			require.NoError(t, err)
			assert.Equal(t, desc, p.Desc)
		}
	})

	t.Run("rejects empty snippet, non-mapping snippet, and invalid names", func(t *testing.T) {
		_, err := ApplySnippet([]byte("profiles: {}\n"), []byte(""), "dev", AddModeCreate)
		assert.Error(t, err)

		_, err = ApplySnippet([]byte("profiles: {}\n"), []byte("- a\n"), "dev", AddModeCreate)
		assert.Error(t, err)

		_, err = ApplySnippet([]byte("profiles: {}\n"), []byte("env: []\n"), "bad name", AddModeCreate)
		assert.Error(t, err)

		_, err = ApplySnippet([]byte("profiles: {}\n"), []byte("env: []\n"), "", AddModeCreate)
		assert.Error(t, err)
	})
}

func TestWriteBytesRefusesBrokenFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	original := "profiles:\n  good:\n    env:\n      - name: A\n        value: '1'\n"
	require.NoError(t, os.WriteFile(path, []byte(original), 0o600))

	cf, err := NewConfigFile(path)
	require.NoError(t, err)

	err = cf.WriteBytes([]byte("profiles: [\n"), nil)
	require.Error(t, err)

	after, rerr := os.ReadFile(path)
	require.NoError(t, rerr)
	assert.Equal(t, original, string(after))
}

func readTempConfig(t *testing.T, data []byte) *Config {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, data, 0o600))
	cf, err := NewConfigFile(path)
	require.NoError(t, err)
	cfg, err := cf.Read()
	require.NoError(t, err, "failed to read:\n%s", string(data))
	return cfg
}
