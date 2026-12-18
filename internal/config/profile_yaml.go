package config

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/goccy/go-yaml"
)

// profile keys that are fields of Profile. every other key of a profile is a
// child profile.
const (
	keyDesc       = "desc"
	keyEnv        = "env"
	keyInitScript = "init-script"
)

// profileFields holds the keys of a profile that are not child profiles
type profileFields struct {
	Desc       string      `yaml:"desc"`
	Env        Envs        `yaml:"env"`
	InitScript interface{} `yaml:"init-script"`
}

// UnmarshalYAML decodes a profile and its child profiles. go-yaml does not
// support `inline` on a map field, so the keys other than desc, env and
// init-script are decoded as child profiles here. anchors, aliases and merge
// keys are already resolved by the decoder when this runs.
func (p *Profile) UnmarshalYAML(unmarshal func(interface{}) error) error {
	var all map[string]interface{}
	if err := unmarshal(&all); err != nil {
		return err
	}

	var fields profileFields
	if err := unmarshal(&fields); err != nil {
		return err
	}

	children := Profiles{}
	for _, key := range sortedKeys(all) {
		if key == keyDesc || key == keyEnv || key == keyInitScript {
			continue
		}
		if _, ok := all[key].(map[string]interface{}); !ok && all[key] != nil {
			return fmt.Errorf("%q is not a profile field (desc, env, init-script), and a child profile must be a mapping", key)
		}
		if err := children.decodeEntry(key, all[key]); err != nil {
			return err
		}
	}

	p.Desc = fields.Desc
	p.Env = fields.Env
	p.InitScript = fields.InitScript
	p.Profiles = children
	return nil
}

// UnmarshalYAML decodes the top-level profiles map, so an error in a profile
// names its full path, such as eks.a.b, instead of only the innermost key
func (p *Profiles) UnmarshalYAML(unmarshal func(interface{}) error) error {
	var all map[string]interface{}
	if err := unmarshal(&all); err != nil {
		return err
	}
	if *p == nil {
		*p = Profiles{}
	}
	for _, key := range sortedKeys(all) {
		if err := p.decodeEntry(key, all[key]); err != nil {
			return err
		}
	}
	return nil
}

// decodeEntry decodes one profile and stores it under key
func (p Profiles) decodeEntry(key string, value interface{}) error {
	child, err := decodeChildProfile(value)
	if err != nil {
		return &childProfileError{key: key, err: err}
	}
	p[key] = child
	return nil
}

// sortedKeys returns the keys of m in order, so the first error is stable
func sortedKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// childProfileError is an error inside a child profile. the child is decoded
// from re-marshaled YAML, so line numbers in its error point into that copy,
// not the config file: only the message is kept, with the profile path
type childProfileError struct {
	key string
	err error
}

func (e *childProfileError) Error() string {
	var child *childProfileError
	if errors.As(e.err, &child) {
		return e.key + "." + child.Error()
	}
	var msg string
	var yerr yaml.Error
	if errors.As(e.err, &yerr) {
		msg = yerr.GetMessage()
	} else {
		msg, _, _ = strings.Cut(e.err.Error(), "\n")
	}
	return fmt.Sprintf("%s: %s", e.key, plainTypeError(msg))
}

// goTypeError matches go-yaml's "cannot unmarshal <go type> into Go struct
// field <struct>.<field> of type <go type>"
var goTypeError = regexp.MustCompile(`^cannot unmarshal (.+?) into Go struct field .* of type string$`)

// plainTypeError rewrites a type error that names Go types, such as a list
// where a value should be, into words. other messages are returned as is
func plainTypeError(msg string) string {
	m := goTypeError.FindStringSubmatch(msg)
	if m == nil {
		return msg
	}
	kind := "a " + m[1]
	switch {
	case strings.HasPrefix(m[1], "[]"):
		kind = "a list"
	case strings.HasPrefix(m[1], "map["):
		kind = "a mapping"
	}
	return "desc, name, value and run must be text, not " + kind
}

// decodeChildProfile decodes an already resolved value into a Profile
func decodeChildProfile(value interface{}) (*Profile, error) {
	child := NewProfile()
	if value == nil {
		return child, nil
	}
	// value came from the decoder, so it always marshals. JSON style quotes
	// every string, so a value such as ".inf" or "0755" is read back as text
	b, _ := yaml.MarshalWithOptions(value, yaml.JSON())
	if err := yaml.Unmarshal(b, child); err != nil {
		return nil, err
	}
	return child, nil
}

// MarshalYAML encodes a profile with desc, env and init-script first, followed
// by its child profiles sorted by name
func (p Profile) MarshalYAML() (interface{}, error) {
	m := yaml.MapSlice{}
	if p.Desc != "" {
		m = append(m, yaml.MapItem{Key: keyDesc, Value: p.Desc})
	}
	if len(p.Env) > 0 {
		m = append(m, yaml.MapItem{Key: keyEnv, Value: p.Env})
	}
	if p.InitScript != nil {
		m = append(m, yaml.MapItem{Key: keyInitScript, Value: p.InitScript})
	}

	names := make([]string, 0, len(p.Profiles))
	for name := range p.Profiles {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		m = append(m, yaml.MapItem{Key: name, Value: p.Profiles[name]})
	}
	return m, nil
}
