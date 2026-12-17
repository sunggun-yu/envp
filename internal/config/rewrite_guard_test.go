package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRewriteLosses(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		want []string
	}{
		{name: "empty", yaml: "", want: nil},
		{name: "plain config", yaml: "default: a\nprofiles:\n  a:\n    env:\n      - name: A\n        value: a\n", want: nil},
		{name: "anchor and alias", yaml: "profiles:\n  a:\n    env: &e\n      - name: A\n        value: a\n  b:\n    env: *e\n", want: []string{"YAML anchors and aliases"}},
		{name: "merge key", yaml: "profiles:\n  a: &a\n    desc: a\n  b:\n    <<: *a\n", want: []string{"YAML anchors and aliases"}},
		{name: "head comment", yaml: "# my profiles\nprofiles: {}\n", want: []string{"comments"}},
		{name: "line comment", yaml: "profiles:\n  a:\n    desc: a # note\n", want: []string{"comments"}},
		{name: "ansible blockinfile markers", yaml: "profiles:\n# BEGIN ANSIBLE MANAGED BLOCK\n  a:\n    desc: a\n# END ANSIBLE MANAGED BLOCK\n", want: []string{"comments"}},
		{name: "extra top-level keys", yaml: "commons: {}\nx-shared: 1\nprofiles: {}\n", want: []string{"top-level keys commons, x-shared"}},
		{name: "all of them", yaml: "# c\ncommons: &c\n  desc: c\nprofiles:\n  a: *c\n", want: []string{"YAML anchors and aliases", "comments", "top-level keys commons"}},
		{name: "top-level is not a map", yaml: "- a\n", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := rewriteLosses([]byte(tt.yaml))
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}

	t.Run("invalid yaml", func(t *testing.T) {
		_, err := rewriteLosses([]byte("profiles: [\n"))
		assert.Error(t, err)
	})
}

func TestCheckRewritable(t *testing.T) {
	write := func(t *testing.T, content string) *ConfigFile {
		t.Helper()
		path := filepath.Join(t.TempDir(), "config.yaml")
		assert.NoError(t, os.WriteFile(path, []byte(content), 0o600))
		return &ConfigFile{name: path}
	}

	t.Run("plain config is rewritable", func(t *testing.T) {
		assert.NoError(t, write(t, "profiles: {}\n").CheckRewritable())
	})

	t.Run("config with comments is not", func(t *testing.T) {
		err := write(t, "# hi\nprofiles: {}\n").CheckRewritable()
		var nre *NotRewritableError
		assert.True(t, errors.As(err, &nre))
		assert.Equal(t, []string{"comments"}, nre.Reasons)
		assert.Contains(t, err.Error(), "--force")
		assert.Contains(t, err.Error(), "comments")
	})

	t.Run("invalid yaml is an error", func(t *testing.T) {
		assert.Error(t, write(t, "profiles: [\n").CheckRewritable())
	})

	t.Run("missing file is rewritable", func(t *testing.T) {
		cf := &ConfigFile{name: filepath.Join(t.TempDir(), "missing.yaml")}
		assert.NoError(t, cf.CheckRewritable())
	})

	t.Run("unreadable path is an error", func(t *testing.T) {
		cf := &ConfigFile{name: t.TempDir()} // a directory cannot be read as a file
		assert.Error(t, cf.CheckRewritable())
	})
}
