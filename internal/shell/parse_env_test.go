package shell

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/sunggun-yu/envp/internal/config"
)

func TestParseEnvsValues(t *testing.T) {
	home, err := os.UserHomeDir()
	assert.NoError(t, err)
	t.Setenv("ENVP_TEST_A", "a")
	t.Setenv("ENVP_TEST_B", "b")

	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "plain", value: "hello", want: "hello"},
		{name: "contains =", value: "a=b==", want: "a=b=="},
		{name: "repeated spaces", value: "hello   world", want: "hello   world"},
		{name: "leading and trailing spaces", value: "  padded  ", want: "  padded  "},
		{name: "tab", value: "a\tb", want: "a\tb"},
		{name: "glob is not expanded", value: "*", want: "*"},
		{name: "glob in a path", value: "/tmp/*.yaml", want: "/tmp/*.yaml"},
		{name: "double quotes are kept", value: `say "hi"`, want: `say "hi"`},
		{name: "single quotes are kept", value: `it's`, want: `it's`},
		{name: "semicolon is not a command separator", value: "a; echo b", want: "a; echo b"},
		{name: "pipe and redirect are literal", value: "a | b > c", want: "a | b > c"},
		{name: "leading ~", value: "~/.kube/config", want: home + "/.kube/config"},
		{name: "only ~", value: "~", want: home},
		{name: "~ not at the start is literal", value: "a~b", want: "a~b"},
		{name: "$HOME", value: "$HOME/x", want: home + "/x"},
		{name: "${VAR}_${VAR}", value: "${ENVP_TEST_A}_${ENVP_TEST_B}", want: "a_b"},
		{name: "$VAR_ joins the name", value: "$ENVP_TEST_A_x", want: ""},
		{name: "command substitution", value: "$(printf '%s' hi)", want: "hi"},
		{name: "command substitution with quotes inside", value: `$(printf '%s' "a  b")`, want: "a  b"},
		{name: "backticks", value: "`printf hi`", want: "hi"},
		{name: "non-ASCII", value: "héllo 世界", want: "héllo 世界"},
		{name: "empty", value: "", want: ""},
		{name: "heredoc delimiter text is safe", value: "EOF\nafter", want: "EOF\nafter"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			envs := config.Envs{}
			envs.AddEnv("V", tt.value)
			err := parseEnvs(envs)
			if tt.want == "" && tt.value != "" {
				// resolving to empty from a non-empty value is reported as an error
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, envs[0].Value)
		})
	}
}

func TestCatPathFallback(t *testing.T) {
	t.Setenv("PATH", "")
	assert.Equal(t, "cat", catPath())
}

func TestExpandHome(t *testing.T) {
	t.Setenv("HOME", "/home/meow")
	assert.Equal(t, "/home/meow/x", expandHome("~/x"))
	assert.Equal(t, "/home/meow", expandHome("~"))
	assert.Equal(t, "~meow/x", expandHome("~meow/x"))
	assert.Equal(t, "x/~", expandHome("x/~"))

	// without a home directory the value is left as it is
	t.Setenv("HOME", "")
	assert.Equal(t, "~/x", expandHome("~/x"))
}

// TestParseEnvsCommandSubstitution covers shapes used in real configs, where
// ~, quotes and backslashes appear inside $(...)
func TestParseEnvsCommandSubstitution(t *testing.T) {
	t.Setenv("HOME", "/home/meow")
	t.Setenv("ENVP_TEST_A", "a")
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "~ inside $()", value: "http://$(printf '%s' ~/x/${ENVP_TEST_A}_${ENVP_TEST_A}):1", want: "http://" + "/home/meow/x/a_a:1"},
		{name: "quotes and backslash inside $()", value: `x:$(printf '%s' a.b | tr -d "\.")`, want: "x:ab"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			envs := config.Envs{}
			envs.AddEnv("V", tt.value)
			assert.NoError(t, parseEnvs(envs))
			assert.Equal(t, tt.want, envs[0].Value)
		})
	}
}
