package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
)

// configWithAnchors has an anchor, an alias, a comment and an extra top-level key
const configWithAnchors = `# shared values
commons:
  proxy: &proxy
    name: HTTPS_PROXY
    value: http://proxy:443
default: a
profiles:
  a:
    env:
      - *proxy
  b:
    env:
      - *proxy
`

func TestWriteCommandsRefuseToDropYAML(t *testing.T) {
	tests := []struct {
		name string
		cmd  func() *cobra.Command
		args []string
	}{
		{name: "add", cmd: addCommand, args: []string{"c", "-e", "A=a"}},
		{name: "edit", cmd: editCommand, args: []string{"a", "-d", "new desc"}},
		{name: "delete", cmd: deleteCommand, args: []string{"b", "--yes"}},
		{name: "use", cmd: useCommand, args: []string{"b"}},
	}

	setup := func(t *testing.T) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "config.yaml")
		assert.NoError(t, os.WriteFile(path, []byte(configWithAnchors), 0o600))
		// commands run initConfig, which loads configFileName into configFile
		original, originalName := configFile, configFileName
		configFileName = path
		t.Cleanup(func() { configFile, configFileName = original, originalName })
		return path
	}

	run := func(c *cobra.Command, args []string) (string, error) {
		var stdout, stderr bytes.Buffer
		c.SetOut(&stdout)
		c.SetErr(&stderr)
		c.SetIn(strings.NewReader(""))
		c.SetArgs(args)
		err := c.Execute()
		return stdout.String(), err
	}

	for _, tt := range tests {
		t.Run(tt.name+" refuses and leaves the file unchanged", func(t *testing.T) {
			path := setup(t)
			_, err := run(tt.cmd(), tt.args)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "--force")
			assert.Contains(t, err.Error(), "anchors")

			after, rerr := os.ReadFile(path)
			assert.NoError(t, rerr)
			assert.Equal(t, configWithAnchors, string(after))
		})

		t.Run(tt.name+" saves with --force", func(t *testing.T) {
			path := setup(t)
			_, err := run(tt.cmd(), append(tt.args, "--force"))
			assert.NoError(t, err)

			after, rerr := os.ReadFile(path)
			assert.NoError(t, rerr)
			assert.NotEqual(t, configWithAnchors, string(after))
		})
	}
}
