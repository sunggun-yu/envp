package config

import (
	"os"
	"path/filepath"
	"strings"
)

// EnvConfigKey is the environment variable that selects the config file. envp
// also sets it for the commands it runs, so a nested envp uses the same file
const EnvConfigKey = "ENVP_CONFIG"

// PathLookup holds what ResolvePath reads, so it can be tested without
// touching the real environment or file system
type PathLookup struct {
	Flag    string                 // value of --config
	Getenv  func(string) string    // os.Getenv
	Home    string                 // user home directory
	Exists  func(path string) bool // reports whether a file exists
	Default string                 // used instead of the XDG and home lookup when set
}

// ResolvePath returns the config file path, in this
// order: --config, ENVP_CONFIG, $XDG_CONFIG_HOME/envp/config.yaml,
// ~/.config/envp/config.yaml.
//
// when XDG_CONFIG_HOME is set but has no envp config and ~/.config does, the
// ~/.config file wins, so setting XDG_CONFIG_HOME never hides an existing
// config. the result is absolute, with ~ and $HOME expanded
func ResolvePath(l PathLookup) string {
	if l.Flag != "" {
		return absPath(l.Flag, l.Home)
	}
	if v := l.Getenv(EnvConfigKey); v != "" {
		return absPath(v, l.Home)
	}
	if l.Default != "" {
		return absPath(l.Default, l.Home)
	}

	home := filepath.Join(l.Home, ".config", "envp", "config.yaml")
	xdgDir := l.Getenv("XDG_CONFIG_HOME")
	// the XDG spec ignores a relative XDG_CONFIG_HOME
	if xdgDir == "" || !filepath.IsAbs(xdgDir) {
		return home
	}
	xdg := filepath.Join(xdgDir, "envp", "config.yaml")
	if !l.Exists(xdg) && l.Exists(home) {
		return home
	}
	return xdg
}

// DefaultPathLookup returns a PathLookup that reads the real environment
func DefaultPathLookup(flag string) PathLookup {
	home, _ := os.UserHomeDir()
	return PathLookup{
		Flag:   flag,
		Getenv: os.Getenv,
		Home:   home,
		Exists: func(p string) bool {
			_, err := os.Stat(p)
			return err == nil
		},
	}
}

// absPath expands a leading ~ or $HOME and makes p absolute
func absPath(p, home string) string {
	for _, prefix := range []string{"~", "$HOME", "${HOME}"} {
		if p == prefix || strings.HasPrefix(p, prefix+"/") {
			p = filepath.Join(home, p[len(prefix):])
			break
		}
	}
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return p
}
