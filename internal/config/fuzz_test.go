package config

import (
	"os"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
)

// FuzzParseEnvFlag checks that any -e value either parses into a non-empty
// name and the text after the first =, or returns an error. it never panics
func FuzzParseEnvFlag(f *testing.F) {
	for _, s := range []string{
		"NAME=value", "NAME=", "=value", "NAME", "", " NAME = value ",
		"A=b=c", "A==", "  =x", "名前=値", "A=\n", "A\x00=b",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		name, value, err := ParseEnvFlag(s)
		if err != nil {
			return
		}
		if name == "" {
			t.Fatalf("ParseEnvFlag(%q) returned an empty name without an error", s)
		}
		if strings.TrimSpace(name) != name {
			t.Fatalf("ParseEnvFlag(%q) returned untrimmed name %q", s, name)
		}
		before, after, found := strings.Cut(s, "=")
		if !found || strings.TrimSpace(before) != name || after != value {
			t.Fatalf("ParseEnvFlag(%q) = (%q, %q), want the text around the first =", s, name, value)
		}
	})
}

// FuzzConfigLoad feeds arbitrary bytes to the config decoder and the
// rewrite guard: bad input returns an error, never a panic, and a config that
// decodes can be listed and saved again
func FuzzConfigLoad(f *testing.F) {
	for _, file := range []string{"../../testdata/config.yaml", "../../testdata/integration/config.yaml"} {
		if b, err := os.ReadFile(file); err == nil {
			f.Add(b)
		}
	}
	for _, s := range []string{
		"",
		"default: a\nprofiles:\n  a:\n    env:\n      - name: A\n        value: b\n",
		"profiles:\n  a:\n    b:\n      c:\n        env: []\n",
		"base: &b\n  - name: A\n    value: x\nprofiles:\n  a:\n    env: *b\n",
		"profiles:\n  a:\n    init-script:\n      - run: echo hi\n",
		"profiles:\n  a:\n    init-script: echo hi\n",
		"profiles: [1, 2]\n",
		"profiles:\n  a: ~\n",
		"profiles:\n  a:\n    env: {name: A}\n",
		"- - -\n",
		"a: *undefined\n",
		"{{{",
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		_, _ = rewriteLosses(b)

		var c Config
		if err := yaml.Unmarshal(b, &c); err != nil {
			return
		}
		if c.Profiles == nil {
			return
		}
		for _, name := range c.ProfileNames() {
			if _, err := c.Profile(name); err != nil {
				t.Fatalf("listed profile %q can't be found: %v", name, err)
			}
		}
		if _, err := yaml.Marshal(&c); err != nil {
			t.Fatalf("decoded config can't be saved: %v", err)
		}
	})
}
