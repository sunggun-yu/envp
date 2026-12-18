package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// a broken config must never echo its values: go-yaml errors include the
// source lines around the error, and those can hold tokens
func TestReadErrorHidesValues(t *testing.T) {
	const secret = "FAKE-SECRET-VALUE-123"

	tests := []struct {
		name   string
		config string
		want   string // error text after "<file>"
	}{
		{
			name: "syntax error next to a secret",
			config: `profiles:
  eks:
    a:
      env:
        - name: TOKEN
          value: ` + secret + `
        - name: Y
         value: broken
`,
			want: ":8:10: value is not allowed in this context",
		},
		{
			name:   "undefined alias",
			config: "profiles:\n  a:\n    desc: " + secret + "\n    env: *nope\n",
			want:   `:4:11: could not find alias "nope"`,
		},
		{
			name:   "duplicate key",
			config: "profiles:\n  a:\n    desc: " + secret + "\n    desc: x\n",
			want:   `:4:5: mapping key "desc" already defined at [3:5]`,
		},
		{
			name:   "misspelled field",
			config: "profiles:\n  eks:\n    a:\n      desc: " + secret + "\n      init_script: echo " + secret + "\n",
			want:   `: eks.a: "init_script" is not a profile field (desc, env, init-script), and a child profile must be a mapping`,
		},
		{
			name:   "wrong type in a nested profile",
			config: "profiles:\n  eks:\n    a:\n      b:\n        env:\n          - " + secret + "\n",
			want:   ": eks.a.b: string was used where mapping is expected",
		},
		{
			name:   "value is a list",
			config: "profiles:\n  eks:\n    a:\n      env:\n        - name: A\n          value: [" + secret + "]\n",
			want:   ": eks.a: desc, name, value and run must be text, not a list",
		},
		{
			name:   "value is a mapping",
			config: "profiles:\n  eks:\n    a:\n      env:\n        - name: A\n          value: {k: " + secret + "}\n",
			want:   ": eks.a: desc, name, value and run must be text, not a mapping",
		},
		{
			name:   "wrong type in a top-level profile",
			config: "profiles:\n  a:\n    env: " + secret + "\n",
			want:   ": a: string was used where sequence is expected",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(name, []byte(tt.config), 0o600); err != nil {
				t.Fatal(err)
			}
			cf, err := NewConfigFile(name)
			if err != nil {
				t.Fatal(err)
			}
			_, err = cf.Read()
			if err == nil {
				t.Fatal("Read() error = nil")
			}
			msg := err.Error()
			if strings.Contains(msg, secret) {
				t.Errorf("error shows a config value: %q", msg)
			}
			if strings.Contains(msg, "\n") {
				t.Errorf("error has more than one line: %q", msg)
			}
			if want := name + tt.want; msg != want {
				t.Errorf("Read() error = %q, want %q", msg, want)
			}
		})
	}
}
