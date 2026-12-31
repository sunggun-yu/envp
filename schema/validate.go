package schema

import (
	"bytes"
	_ "embed"
	"fmt"
	"strings"
	"sync"

	"github.com/goccy/go-yaml"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

//go:embed config.schema.json
var configSchemaJSON []byte

var (
	compileOnce    sync.Once
	compiledSchema *jsonschema.Schema
	compileErr     error
)

func getCompiledSchema() (*jsonschema.Schema, error) {
	compileOnce.Do(func() {
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(configSchemaJSON))
		if err != nil {
			compileErr = fmt.Errorf("failed to parse embedded config schema: %w", err)
			return
		}
		c := jsonschema.NewCompiler()
		c.DefaultDraft(jsonschema.Draft2020)
		if err := c.AddResource("config.schema.json", doc); err != nil {
			compileErr = fmt.Errorf("failed to load embedded config schema: %w", err)
			return
		}
		compiledSchema, compileErr = c.Compile("config.schema.json")
	})
	return compiledSchema, compileErr
}

// Validate checks a YAML config document against config.schema.json after
// resolving anchors, aliases, and merge keys. Error messages report the schema
// path and rule without echoing raw instance values, which may hold secrets.
func Validate(src []byte) error {
	s, err := getCompiledSchema()
	if err != nil {
		return err
	}
	j, err := yaml.YAMLToJSON(src)
	if err != nil {
		return fmt.Errorf("invalid YAML: %s", firstLine(err.Error()))
	}
	trimmed := bytes.TrimSpace(j)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	v, err := jsonschema.UnmarshalJSON(bytes.NewReader(j))
	if err != nil {
		return fmt.Errorf("invalid config document: %s", firstLine(err.Error()))
	}
	if err := s.Validate(v); err != nil {
		return formatValidationError(err)
	}
	return nil
}

func formatValidationError(err error) error {
	ve, ok := err.(*jsonschema.ValidationError)
	if !ok {
		return fmt.Errorf("config validation failed: %s", firstLine(err.Error()))
	}
	// Walk to the deepest leaf validation error so the user gets the concrete rule.
	leaf := ve
	for len(leaf.Causes) > 0 {
		leaf = leaf.Causes[0]
	}
	loc := "/" + strings.Join(leaf.InstanceLocation, "/")
	kw := strings.Join(leaf.ErrorKind.KeywordPath(), "/")
	// Report location and schema rule keyword only; never echo raw instance values
	// because env values and init-script entries may contain secrets.
	return fmt.Errorf("config validation failed at %s (schema rule: %s)", loc, kw)
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}
