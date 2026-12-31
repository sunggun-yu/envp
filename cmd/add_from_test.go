package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAddFromCommand(t *testing.T) {
	const baseConfig = `# shared anchors
commons:
  proxy: &proxy
    name: HTTPS_PROXY
    value: http://proxy:3128
profiles:
  existing:
    desc: old
    env:
      - name: KEEP
        value: '1'
`

	setup := func(t *testing.T, content string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "config.yaml")
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
		original, originalName := configFile, configFileName
		configFileName = path
		t.Cleanup(func() { configFile, configFileName = original, originalName })
		return path
	}

	run := func(stdin string, args ...string) (string, error) {
		c := addCommand()
		var stdout, stderr bytes.Buffer
		c.SetOut(&stdout)
		c.SetErr(&stderr)
		c.SetIn(strings.NewReader(stdin))
		c.SetArgs(args)
		err := c.Execute()
		return stdout.String(), err
	}

	t.Run("adds profile from file using existing anchor", func(t *testing.T) {
		cfgPath := setup(t, baseConfig)
		snippetPath := filepath.Join(t.TempDir(), "dev.yaml")
		require.NoError(t, os.WriteFile(snippetPath, []byte(`desc: dev
env:
  - <<: *proxy
  - name: FOO
    value: bar
`), 0o600))

		out, err := run("", "dev", "--from", snippetPath)
		require.NoError(t, err)
		assert.Contains(t, out, "Profile dev added successfully")

		raw, err := os.ReadFile(cfgPath)
		require.NoError(t, err)
		assert.Contains(t, string(raw), "proxy: &proxy")
		assert.Contains(t, string(raw), "*proxy")
		assert.Contains(t, string(raw), "# shared anchors")
	})

	t.Run("reads snippet from stdin with --from -", func(t *testing.T) {
		cfgPath := setup(t, baseConfig)
		snippet := "desc: from stdin\nenv:\n  - name: STDIN_VAR\n    value: yes\n"

		_, err := run(snippet, "stdin-prof", "--from", "-")
		require.NoError(t, err)

		raw, err := os.ReadFile(cfgPath)
		require.NoError(t, err)
		assert.Contains(t, string(raw), "stdin-prof:")
		assert.Contains(t, string(raw), "STDIN_VAR")
	})

	t.Run("reads profiles map snippet", func(t *testing.T) {
		cfgPath := setup(t, "profiles: {}\n")
		snippet := "profiles:\n  one:\n    env:\n      - name: A\n        value: '1'\n  two:\n    env:\n      - name: B\n        value: '2'\n"

		_, err := run(snippet, "--from", "-")
		require.NoError(t, err)

		raw, err := os.ReadFile(cfgPath)
		require.NoError(t, err)
		assert.Contains(t, string(raw), "one:")
		assert.Contains(t, string(raw), "two:")
	})

	t.Run("fails on existing profile without --merge or --replace", func(t *testing.T) {
		cfgPath := setup(t, baseConfig)
		_, err := run("env:\n  - name: X\n    value: '1'\n", "existing", "--from", "-")
		require.Error(t, err)

		raw, rerr := os.ReadFile(cfgPath)
		require.NoError(t, rerr)
		assert.Equal(t, baseConfig, string(raw))
	})

	t.Run("merges into existing profile with --merge", func(t *testing.T) {
		cfgPath := setup(t, baseConfig)
		_, err := run("desc: merged\nenv:\n  - name: NEW\n    value: '2'\n", "existing", "--from", "-", "--merge")
		require.NoError(t, err)

		cfg, err := configFile.Read()
		require.NoError(t, err)
		p, err := cfg.Profile("existing")
		require.NoError(t, err)
		assert.Equal(t, "merged", p.Desc)
		assert.Len(t, p.Env, 2)

		raw, rerr := os.ReadFile(cfgPath)
		require.NoError(t, rerr)
		assert.Contains(t, string(raw), "KEEP")
		assert.Contains(t, string(raw), "NEW")
	})

	t.Run("replaces existing profile with --replace", func(t *testing.T) {
		cfgPath := setup(t, baseConfig)
		_, err := run("desc: replaced\nenv:\n  - name: ONLY\n    value: '9'\n", "existing", "--from", "-", "--replace")
		require.NoError(t, err)

		raw, rerr := os.ReadFile(cfgPath)
		require.NoError(t, rerr)
		assert.Contains(t, string(raw), "ONLY")
		assert.NotContains(t, string(raw), "KEEP")
	})

	t.Run("refuses snippet with undefined alias and leaves file untouched", func(t *testing.T) {
		cfgPath := setup(t, baseConfig)
		_, err := run("env:\n  - <<: *nope\n", "dev", "--from", "-")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "*nope")

		raw, rerr := os.ReadFile(cfgPath)
		require.NoError(t, rerr)
		assert.Equal(t, baseConfig, string(raw))
	})

	t.Run("refuses schema-invalid snippet and leaves file untouched", func(t *testing.T) {
		cfgPath := setup(t, baseConfig)
		// Misspelled init_script and invalid env name must both be rejected by schema validation.
		_, err := run("init_script: secret-value\n", "dev", "--from", "-")
		require.Error(t, err)
		assert.NotContains(t, err.Error(), "secret-value")

		raw, rerr := os.ReadFile(cfgPath)
		require.NoError(t, rerr)
		assert.Equal(t, baseConfig, string(raw))

		_, err = run("env:\n  - name: 1BAD\n    value: x\n", "dev", "--from", "-")
		require.Error(t, err)

		raw, rerr = os.ReadFile(cfgPath)
		require.NoError(t, rerr)
		assert.Equal(t, baseConfig, string(raw))
	})

	t.Run("rejects invalid flag combinations", func(t *testing.T) {
		setup(t, baseConfig)
		_, err := run("env: []\n", "dev", "--from", "-", "--merge", "--replace")
		assert.Error(t, err)

		_, err = run("env: []\n", "dev", "--from", "-", "-e", "A=1")
		assert.Error(t, err)

		_, err = run("env: []\n", "dev", "--from", "-", "-d", "desc")
		assert.Error(t, err)

		_, err = run("", "dev", "-e", "A=1", "--merge")
		assert.Error(t, err)
	})
}
