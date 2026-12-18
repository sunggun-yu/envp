package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolvePath(t *testing.T) {
	const home = "/home/meow"
	homeCfg := "/home/meow/.config/envp/config.yaml"
	xdgCfg := "/xdg/envp/config.yaml"

	tests := []struct {
		name     string
		flag     string
		env      map[string]string
		fallback string
		existing []string
		want     string
	}{
		{name: "home config by default", want: homeCfg},
		{name: "flag wins over everything", flag: "/tmp/a.yaml",
			env: map[string]string{"ENVP_CONFIG": "/tmp/b.yaml", "XDG_CONFIG_HOME": "/xdg"}, fallback: "/tmp/c.yaml", want: "/tmp/a.yaml"},
		{name: "ENVP_CONFIG wins over XDG and fallback",
			env: map[string]string{"ENVP_CONFIG": "/tmp/b.yaml", "XDG_CONFIG_HOME": "/xdg"}, fallback: "/tmp/c.yaml", want: "/tmp/b.yaml"},
		{name: "fallback wins over XDG and home", fallback: "/tmp/c.yaml",
			env: map[string]string{"XDG_CONFIG_HOME": "/xdg"}, want: "/tmp/c.yaml"},
		{name: "XDG when it has a config", env: map[string]string{"XDG_CONFIG_HOME": "/xdg"},
			existing: []string{xdgCfg, homeCfg}, want: xdgCfg},
		{name: "XDG when neither exists", env: map[string]string{"XDG_CONFIG_HOME": "/xdg"}, want: xdgCfg},
		{name: "home when only home exists", env: map[string]string{"XDG_CONFIG_HOME": "/xdg"},
			existing: []string{homeCfg}, want: homeCfg},
		{name: "relative XDG is ignored", env: map[string]string{"XDG_CONFIG_HOME": "xdg"}, want: homeCfg},
		{name: "flag with ~", flag: "~/envp.yaml", want: "/home/meow/envp.yaml"},
		{name: "ENVP_CONFIG with $HOME", env: map[string]string{"ENVP_CONFIG": "$HOME/x/envp.yaml"}, want: "/home/meow/x/envp.yaml"},
		{name: "ENVP_CONFIG with ${HOME}", env: map[string]string{"ENVP_CONFIG": "${HOME}/envp.yaml"}, want: "/home/meow/envp.yaml"},
		{name: "~user is not expanded", flag: "/abs/~meow.yaml", want: "/abs/~meow.yaml"},
		{name: "cleans the path", flag: "/tmp/../tmp/./a.yaml", want: "/tmp/a.yaml"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ResolvePath(PathLookup{
				Flag:    tt.flag,
				Getenv:  func(k string) string { return tt.env[k] },
				Home:    home,
				Default: tt.fallback,
				Exists: func(p string) bool {
					for _, e := range tt.existing {
						if e == p {
							return true
						}
					}
					return false
				},
			})
			if got != tt.want {
				t.Errorf("ResolvePath() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResolvePathRelative(t *testing.T) {
	t.Chdir(t.TempDir())
	got := ResolvePath(PathLookup{Flag: "envp.yaml", Getenv: func(string) string { return "" }})
	if got[0] != '/' {
		t.Errorf("ResolvePath() = %q, want an absolute path", got)
	}
}

func TestDefaultPathLookup(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(existing, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(EnvConfigKey, existing)

	l := DefaultPathLookup("")
	if l.Home == "" {
		t.Error("Home is empty")
	}
	if got := l.Getenv(EnvConfigKey); got != existing {
		t.Errorf("Getenv(%s) = %q, want %q", EnvConfigKey, got, existing)
	}
	if !l.Exists(existing) {
		t.Errorf("Exists(%q) = false, want true", existing)
	}
	if l.Exists(filepath.Join(dir, "missing.yaml")) {
		t.Error("Exists(missing) = true, want false")
	}
	if got := ResolvePath(l); got != existing {
		t.Errorf("ResolvePath() = %q, want %q", got, existing)
	}
	if got := ResolvePath(DefaultPathLookup("/tmp/flag.yaml")); got != "/tmp/flag.yaml" {
		t.Errorf("ResolvePath() with flag = %q, want /tmp/flag.yaml", got)
	}
}

func TestConfigFileName(t *testing.T) {
	name := filepath.Join(t.TempDir(), "config.yaml")
	cf, err := NewConfigFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if cf.Name() != name {
		t.Errorf("Name() = %q, want %q", cf.Name(), name)
	}
}
