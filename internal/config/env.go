package config

import (
	"fmt"
	"sort"
	"strings"
)

// Env represent environment variable name and value
// go yaml doesn't support capitalized key. so follow k8s env format
type Env struct {
	Name  string `mapstructure:"name" yaml:"name"`
	Value string `mapstructure:"value" yaml:"value"`
}

// Override String() to make it KEY=VAL format
func (e Env) String() string {
	return fmt.Sprint(e.Name, "=", e.Value)
}

// Envs is slice of Env
type Envs []*Env

func (e *Envs) AddEnv(name, value string) {
	env := &Env{Name: name, Value: value}
	*e = append(*e, env)
}

// Strings returns KEY=VAL array of Env
func (e Envs) Strings() []string {
	s := []string{}
	for _, i := range e {
		s = append(s, i.String())
	}
	return s
}

// Override strings() of Envs go generate comma separated string. this will be used for displaying env vars in list and start command.
func (e Envs) String() string {
	s := []string{}
	for _, i := range e {
		s = append(s, i.String())
	}
	r := strings.Join(s, ",")
	return r
}

// ParseEnvFlag parses one "NAME=value" flag value. it splits on the first "=",
// so the value may contain "=" (base64, URLs with query strings). the value may
// be empty. an entry with no "=" or with an empty name is an error.
func ParseEnvFlag(s string) (name, value string, err error) {
	name, value, found := strings.Cut(s, "=")
	name = strings.TrimSpace(name)
	if !found {
		return "", "", fmt.Errorf("invalid env %q: must be NAME=value", s)
	}
	if name == "" {
		return "", "", fmt.Errorf("invalid env %q: name is empty", s)
	}
	return name, value, nil
}

// ParseEnvFlagToMap parses "NAME=value" flag values into a map of name to value.
// it returns nil for no values, and an error for the first invalid value.
func ParseEnvFlagToMap(envs []string) (map[string]string, error) {
	if len(envs) == 0 {
		return nil, nil
	}

	r := map[string]string{}
	for _, s := range envs {
		name, value, err := ParseEnvFlag(s)
		if err != nil {
			return nil, err
		}
		r[name] = value
	}
	return r, nil
}

// ParseEnvFlagToEnv parses "NAME=value" flag values into sorted Envs.
// it returns nil for no values, and an error for the first invalid value.
// when a name is given more than once, the last value wins.
func ParseEnvFlagToEnv(args []string) (Envs, error) {
	m, err := ParseEnvFlagToMap(args)
	if err != nil || m == nil {
		return nil, err
	}
	return MapToEnv(m), nil
}

// MapToEnv parse string map to slice of Env
func MapToEnv(m map[string]string) Envs {
	r := []*Env{}
	for k, v := range m {
		r = append(r, &Env{
			Name:  k,
			Value: v,
		})
	}
	// sort it by env name
	SortEnv(r)
	return r
}

// SortEnv sort []Env by name asc
func SortEnv(e []*Env) {
	// sort it by env name
	sort.Slice(e, func(i, j int) bool {
		return e[i].Name < e[j].Name
	})
}
