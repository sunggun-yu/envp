package config

import (
	"testing"

	"github.com/goccy/go-yaml"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProfileUnmarshalYAML(t *testing.T) {
	in := `
commons:
  proxy: &proxy
    name: HTTPS_PROXY
    value: http://proxy:443
  base: &base
    desc: base
    init-script: echo base
profiles:
  org:
    desc: org
    team:
      desc: team
      env:
        - *proxy
        - name: A
          value: a=b
      svc:
        <<: *base
        env:
          - name: B
            value: b
    empty:
    scripts:
      init-script:
        - run: echo 1
        - run: echo 2
`
	var c struct {
		Profiles Profiles `yaml:"profiles"`
	}
	require.NoError(t, yaml.Unmarshal([]byte(in), &c))

	org, err := c.Profiles.FindProfile("org")
	require.NoError(t, err)
	assert.Equal(t, "org", org.Desc)

	team, err := c.Profiles.FindProfile("org.team")
	require.NoError(t, err)
	assert.Equal(t, "team", team.Desc)
	assert.Equal(t, []string{"HTTPS_PROXY=http://proxy:443", "A=a=b"}, team.Env.Strings())

	svc, err := c.Profiles.FindProfile("org.team.svc")
	require.NoError(t, err)
	assert.Equal(t, "base", svc.Desc, "merge key")
	assert.Equal(t, "echo base", svc.InitScript, "merge key")
	assert.Equal(t, []string{"B=b"}, svc.Env.Strings())

	empty, err := c.Profiles.FindProfile("org.empty")
	require.NoError(t, err)
	assert.Empty(t, empty.Desc)
	assert.Empty(t, empty.Env)

	scripts, err := c.Profiles.FindProfile("org.scripts")
	require.NoError(t, err)
	assert.Len(t, scripts.InitScripts(), 2)

	// ProfileNames lists only profiles that have env
	assert.ElementsMatch(t, []string{"org.team", "org.team.svc"}, c.Profiles.ProfileNames())
}

func TestProfileUnmarshalYAMLErrors(t *testing.T) {
	tests := []struct {
		name string
		yaml string
	}{
		{name: "desc is a map", yaml: "a:\n  desc:\n    x: y\n"},
		{name: "env is a string", yaml: "a:\n  env: nope\n"},
		{name: "child is a string", yaml: "a:\n  child: nope\n"},
		{name: "grandchild is a list", yaml: "a:\n  child:\n    grandchild: [1, 2]\n"},
		{name: "profile is a list", yaml: "a:\n  - x\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var p Profiles
			assert.Error(t, yaml.Unmarshal([]byte(tt.yaml), &p))
		})
	}
}

func TestProfileMarshalYAMLRoundTrip(t *testing.T) {
	p := Profiles{
		"b": &Profile{Desc: "b", Profiles: Profiles{}},
		"a": &Profile{
			Desc:       "a",
			Env:        Envs{{Name: "X", Value: "a=b"}},
			InitScript: "echo a",
			Profiles: Profiles{
				"z": &Profile{Desc: "z", Profiles: Profiles{}},
				"y": &Profile{Env: Envs{{Name: "Y", Value: "  spaced  "}}, Profiles: Profiles{}},
			},
		},
	}
	out, err := yaml.Marshal(p)
	require.NoError(t, err)

	// fields come first, then children sorted by name
	assert.Equal(t, `a:
  desc: a
  env:
  - name: X
    value: a=b
  init-script: echo a
  "y":
    env:
    - name: "Y"
      value: "  spaced  "
  z:
    desc: z
b:
  desc: b
`, string(out))

	var back Profiles
	require.NoError(t, yaml.Unmarshal(out, &back))
	assert.ElementsMatch(t, p.ProfileNames(), back.ProfileNames())
	y, err := back.FindProfile("a.y")
	require.NoError(t, err)
	assert.Equal(t, "  spaced  ", y.Env[0].Value)
}

func TestUnknownTopLevelKeysShapes(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		want []string
	}{
		{name: "single known key", yaml: "profiles: {}\n", want: nil},
		{name: "single unknown key", yaml: "commons: {}\n", want: []string{"commons"}},
		{name: "scalar document", yaml: "hello\n", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := rewriteLosses([]byte(tt.yaml))
			require.NoError(t, err)
			if tt.want == nil {
				assert.Empty(t, got)
				return
			}
			assert.Equal(t, []string{"top-level keys " + tt.want[0]}, got)
		})
	}
}
