package config

import (
	"sort"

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
	for key, value := range all {
		if key == keyDesc || key == keyEnv || key == keyInitScript {
			continue
		}
		child, err := decodeChildProfile(value)
		if err != nil {
			return err
		}
		children[key] = child
	}

	p.Desc = fields.Desc
	p.Env = fields.Env
	p.InitScript = fields.InitScript
	p.Profiles = children
	return nil
}

// decodeChildProfile decodes an already resolved value into a Profile
func decodeChildProfile(value interface{}) (*Profile, error) {
	child := NewProfile()
	if value == nil {
		return child, nil
	}
	// value came from the decoder, so it always marshals
	b, _ := yaml.Marshal(value)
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
