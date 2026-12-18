package config

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// values are text: an unquoted number or boolean must reach the command as
// written, as it did with gopkg.in/yaml.v3 in 1.6.0
func TestScalarValuesKeepText(t *testing.T) {
	values := []string{
		"1.30", "1.0", ".5", "0755", "0x1F", "0o17", "1e3", "1_000", "+1", "-0",
		"12345678901234567890", ".inf", ".nan",
		"true", "false", "True", "yes", "no", "on", "off",
		"2026-12-18", "12:30:00",
	}
	// where the value sits: a top-level profile, a nested one, and an env
	// entry that comes from an anchor
	shapes := map[string]struct {
		config  func(v string) string
		profile string
	}{
		"top-level": {
			config:  func(v string) string { return "profiles:\n  p:\n    env:\n      - name: V\n        value: " + v + "\n" },
			profile: "p",
		},
		"nested": {
			config: func(v string) string {
				return "profiles:\n  g:\n    p:\n      env:\n        - { name: V, value: " + v + " }\n"
			},
			profile: "g.p",
		},
		"anchor": {
			config: func(v string) string {
				return "commons:\n  v: &v\n    name: V\n    value: " + v + "\nprofiles:\n  g:\n    p:\n      env:\n        - *v\n"
			},
			profile: "g.p",
		},
		"merge key": {
			config: func(v string) string {
				return "commons:\n  v: &v\n    name: V\n    value: " + v + "\nprofiles:\n  p:\n    env:\n      - <<: *v\n"
			},
			profile: "p",
		},
	}

	for shape, s := range shapes {
		for _, v := range values {
			t.Run(fmt.Sprintf("%s/%s", shape, v), func(t *testing.T) {
				p := readProfile(t, s.config(v), s.profile)
				if len(p.Env) != 1 || p.Env[0].Name != "V" || p.Env[0].Value != v {
					t.Errorf("env = %v, want V=%s", p.Env, v)
				}
			})
		}
	}
}

func TestScalarEdgeCases(t *testing.T) {
	tests := []struct {
		name      string
		entry     string
		wantName  string
		wantValue string
	}{
		{name: "null is empty", entry: "{ name: V, value: null }", wantName: "V", wantValue: ""},
		{name: "tilde is empty", entry: "{ name: V, value: ~ }", wantName: "V", wantValue: ""},
		{name: "missing value is empty", entry: "{ name: V }", wantName: "V", wantValue: ""},
		{name: "double quoted", entry: `{ name: V, value: "1.30" }`, wantName: "V", wantValue: "1.30"},
		{name: "single quoted", entry: `{ name: V, value: '0755' }`, wantName: "V", wantValue: "0755"},
		{name: "name TRUE", entry: "{ name: TRUE, value: x }", wantName: "TRUE", wantValue: "x"},
		{name: "name NULL", entry: "{ name: NULL, value: x }", wantName: "", wantValue: "x"},
		{name: "name 123", entry: "{ name: 123, value: x }", wantName: "123", wantValue: "x"},
		{name: "explicit tag is left to YAML", entry: "{ name: V, value: !!str 0755 }", wantName: "V", wantValue: "0755"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := readProfile(t, "profiles:\n  p:\n    env:\n      - "+tt.entry+"\n", "p")
			if len(p.Env) != 1 || p.Env[0].Name != tt.wantName || p.Env[0].Value != tt.wantValue {
				t.Errorf("env = %v, want %s=%s", p.Env, tt.wantName, tt.wantValue)
			}
		})
	}

	t.Run("desc and init-script keep text too", func(t *testing.T) {
		p := readProfile(t, "profiles:\n  p:\n    desc: 1.30\n    init-script: 0755\n", "p")
		if p.Desc != "1.30" {
			t.Errorf("desc = %q, want 1.30", p.Desc)
		}
		if got := p.InitScripts(); len(got) != 1 || got[0] != "0755" {
			t.Errorf("init-script = %q, want [0755]", got)
		}
	})

	t.Run("a block scalar keeps its text", func(t *testing.T) {
		p := readProfile(t, "profiles:\n  p:\n    env:\n      - name: V\n        value: |-\n          1.30\n", "p")
		if p.Env[0].Value != "1.30" {
			t.Errorf("value = %q, want 1.30", p.Env[0].Value)
		}
	})
}

func readProfile(t *testing.T, config, profile string) *NamedProfile {
	t.Helper()
	name := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(name, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	cf, err := NewConfigFile(name)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := cf.Read()
	if err != nil {
		t.Fatal(err)
	}
	p, err := cfg.Profile(profile)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestScalarTextOtherNodes(t *testing.T) {
	t.Run("empty file", func(t *testing.T) {
		for _, src := range []string{"", "# only a comment\n"} {
			name := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(name, []byte(src), 0o600); err != nil {
				t.Fatal(err)
			}
			cf, err := NewConfigFile(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := cf.Read(); err != nil {
				t.Errorf("Read(%q) error = %v", src, err)
			}
		}
	})
	t.Run("explicit key and other tags", func(t *testing.T) {
		p := readProfile(t, "profiles:\n  ? p\n  : env:\n      - { name: V, value: !!float 1.30 }\n      - { name: W, value: 0755 }\n", "p")
		if len(p.Env) != 2 || p.Env[1].Value != "0755" {
			t.Errorf("env = %v", p.Env)
		}
	})
	t.Run("number as profile name", func(t *testing.T) {
		p := readProfile(t, "profiles:\n  0755:\n    env:\n      - { name: V, value: x }\n", "0755")
		if len(p.Env) != 1 {
			t.Errorf("env = %v", p.Env)
		}
	})
}
