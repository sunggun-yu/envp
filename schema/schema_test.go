// Package schema holds the JSON Schema of the envp config file. The schema is
// a plain file for editors and other tools; these tests keep it in step with
// what envp loads.
package schema

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/sunggun-yu/envp/internal/config"
)

const schemaFile = "config.schema.json"

func compile(t *testing.T) *jsonschema.Schema {
	t.Helper()
	f, err := os.Open(schemaFile)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	doc, err := jsonschema.UnmarshalJSON(f)
	if err != nil {
		t.Fatal(err)
	}
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft2020)
	if err := c.AddResource(schemaFile, doc); err != nil {
		t.Fatal(err)
	}
	s, err := c.Compile(schemaFile)
	if err != nil {
		t.Fatalf("schema does not compile: %v", err)
	}
	return s
}

// validate checks a YAML config the way an editor does: anchors, aliases and
// merge keys are resolved first
func validate(t *testing.T, s *jsonschema.Schema, src []byte) error {
	t.Helper()
	j, err := yaml.YAMLToJSON(src)
	if err != nil {
		t.Fatalf("not valid YAML: %v", err)
	}
	v, err := jsonschema.UnmarshalJSON(bytes.NewReader(j))
	if err != nil {
		t.Fatal(err)
	}
	return s.Validate(v)
}

// loads reports whether envp itself loads src without an error
func loads(t *testing.T, src []byte) bool {
	t.Helper()
	name := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(name, src, 0o600); err != nil {
		t.Fatal(err)
	}
	cf, err := config.NewConfigFile(name)
	if err != nil {
		t.Fatal(err)
	}
	_, err = cf.Read()
	return err == nil
}

func TestRepoConfigsMatchSchema(t *testing.T) {
	s := compile(t)
	// testdata/config.yaml is left out on purpose: it has init-script steps
	// without run, to test that envp skips them, and the schema rejects those
	for _, f := range []string{"../testdata/integration/config.yaml"} {
		t.Run(f, func(t *testing.T) {
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if err := validate(t, s, src); err != nil {
				t.Errorf("%s does not match the schema:\n%v", f, err)
			}
		})
	}
}

// every config example in the README must match the schema
func TestReadmeExamplesMatchSchema(t *testing.T) {
	s := compile(t)
	readme, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	blocks := regexp.MustCompile("(?s)```yaml\n(.*?)```").FindAllStringSubmatch(string(readme), -1)
	n := 0
	for i, b := range blocks {
		if !strings.Contains(b[1], "profiles:") {
			continue
		}
		n++
		if err := validate(t, s, []byte(b[1])); err != nil {
			t.Errorf("README yaml block %d does not match the schema:\n%v\n%s", i+1, err, b[1])
		}
	}
	if n == 0 {
		t.Fatal("found no config example in README.md")
	}
}

func TestSchema(t *testing.T) {
	s := compile(t)
	tests := []struct {
		name   string
		config string
		valid  bool
		// loads is whether envp 1.x loads the file. the schema is stricter
		// only where envp silently drops or misreads data
		loads bool
	}{
		{name: "empty profiles", config: "profiles: {}\n", valid: true, loads: true},
		{name: "null profiles", config: "profiles:\n", valid: true, loads: true},
		{name: "default key", config: "default: a\nprofiles:\n  a:\n    desc: x\n", valid: true, loads: true},
		{name: "full profile", valid: true, loads: true, config: `profiles:
  a:
    desc: dev
    env:
      - name: A
        value: a
      - name: N
        value: 123
      - name: EMPTY
    init-script:
      - run: echo one
      - run: |
          echo two
`},
		{name: "init-script as a string", config: "profiles:\n  a:\n    init-script: echo hi\n", valid: true, loads: true},
		{name: "nested profiles", config: "profiles:\n  eks:\n    desc: group\n    dev:\n      env:\n        - name: A\n          value: a\n      blue: {}\n", valid: true, loads: true},
		{name: "anchors in a top-level block", valid: true, loads: true, config: `commons:
  login: &login |
    echo login
  proxy: &proxy
    name: HTTPS_PROXY
    value: http://proxy:3128
profiles:
  a:
    env:
      - <<: *proxy
      - name: B
        value: b
    init-script:
      - run: *login
`},
		{name: "misspelled field with a string value", config: "profiles:\n  a:\n    init_script: echo hi\n", valid: false, loads: false},
		{name: "env is not a list", config: "profiles:\n  a:\n    env: A=a\n", valid: false, loads: false},
		{name: "space in a profile name", config: "profiles:\n  my profile:\n    desc: x\n", valid: false, loads: true},
		{name: "dot in a profile name", config: "profiles:\n  a.b:\n    desc: x\n", valid: false, loads: true},
		{name: "env entry without name", config: "profiles:\n  a:\n    env:\n      - value: x\n", valid: false, loads: true},
		{name: "misspelled env key", config: "profiles:\n  a:\n    env:\n      - name: A\n        valu: x\n", valid: false, loads: true},
		{name: "unquoted TRUE and 123 as env names", config: "profiles:\n  a:\n    env:\n      - name: TRUE\n        value: x\n      - name: 123\n        value: y\n", valid: true, loads: true},
		{name: "null env name", config: "profiles:\n  a:\n    env:\n      - name: null\n        value: x\n", valid: false, loads: true},
		{name: "space in an env name", config: "profiles:\n  a:\n    env:\n      - name: MY VAR\n        value: x\n", valid: false, loads: true},
		{name: "env name starting with a digit", config: "profiles:\n  a:\n    env:\n      - name: 1X\n        value: x\n", valid: false, loads: true},
		{name: "empty env name", config: "profiles:\n  a:\n    env:\n      - name: \"\"\n        value: x\n", valid: false, loads: true},
		{name: "lowercase env name", config: "profiles:\n  a:\n    env:\n      - name: http_proxy\n        value: x\n", valid: true, loads: true},
		{name: "= in an env name", config: "profiles:\n  a:\n    env:\n      - name: A=B\n        value: x\n", valid: false, loads: true},
		{name: "init-script step without run", config: "profiles:\n  a:\n    init-script:\n      - echo hi\n", valid: false, loads: true},
		{name: "misspelled init-script key", config: "profiles:\n  a:\n    init-script:\n      - rn: echo hi\n", valid: false, loads: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validate(t, s, []byte(tt.config))
			if tt.valid && err != nil {
				t.Errorf("want valid, got:\n%v", err)
			}
			if !tt.valid && err == nil {
				t.Error("want a schema error, got none")
			}
			if got := loads(t, []byte(tt.config)); got != tt.loads {
				t.Errorf("envp loads = %v, want %v", got, tt.loads)
			}
		})
	}
}
