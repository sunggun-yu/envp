package util

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExpandHomeDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "tilde alone", in: "~", want: home},
		{name: "tilde prefix", in: "~/.config/envp/config.yaml", want: home + "/.config/envp/config.yaml"},
		{name: "$HOME alone", in: "$HOME", want: home},
		{name: "$HOME prefix", in: "$HOME/.config/envp", want: home + "/.config/envp"},
		{name: "only the prefix is expanded", in: "~/a/~/b", want: home + "/a/~/b"},
		{name: "absolute path unchanged", in: "/tmp/something/something", want: "/tmp/something/something"},
		{name: "relative path unchanged", in: "config.yaml", want: "config.yaml"},
		{name: "$HOME in the middle unchanged", in: "/x/$HOME", want: "/x/$HOME"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ExpandHomeDir(tt.in)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestExpandHomeDirWithoutHome(t *testing.T) {
	t.Setenv("HOME", "")

	for _, in := range []string{"~/x", "$HOME/something/something"} {
		t.Run(in, func(t *testing.T) {
			got, err := ExpandHomeDir(in)
			assert.Error(t, err)
			assert.Equal(t, in, got, "returns the input on error")
		})
	}
}

func TestEnsureConfigFilePath(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T, base string) string // returns the path to ensure
		wantErr bool
	}{
		{
			name:  "existing directory",
			setup: func(t *testing.T, base string) string { return base },
		},
		{
			name:  "missing directory is created",
			setup: func(t *testing.T, base string) string { return filepath.Join(base, "envp") },
		},
		{
			name:  "missing nested directories are created",
			setup: func(t *testing.T, base string) string { return filepath.Join(base, "a", "b", "c") },
		},
		{
			name: "a file where a directory should be",
			setup: func(t *testing.T, base string) string {
				f := filepath.Join(base, "file")
				require.NoError(t, os.WriteFile(f, nil, 0o600))
				return filepath.Join(f, "envp")
			},
			wantErr: true,
		},
		{
			name: "parent without write permission",
			setup: func(t *testing.T, base string) string {
				parent := filepath.Join(base, "read-only")
				require.NoError(t, os.Mkdir(parent, 0o555))
				// let t.TempDir clean it up
				t.Cleanup(func() { _ = os.Chmod(parent, 0o755) })
				return filepath.Join(parent, "child", "grandchild")
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.setup(t, t.TempDir())

			got, err := EnsureConfigFilePath(path)
			assert.Equal(t, path, got)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			info, err := os.Stat(path)
			require.NoError(t, err)
			assert.True(t, info.IsDir())
		})
	}
}

func TestEnsureConfigFilePathExpandsHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	got, err := EnsureConfigFilePath("~/.config/envp")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(home, ".config", "envp"), got)
	assert.DirExists(t, got)
}

func TestEnsureConfigFilePathWithoutHome(t *testing.T) {
	t.Setenv("HOME", "")

	path := "$HOME/something/something"
	got, err := EnsureConfigFilePath(path)
	assert.Error(t, err)
	assert.Equal(t, path, got)
}
