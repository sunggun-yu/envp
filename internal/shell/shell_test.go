package shell

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/sunggun-yu/envp/internal/config"
)

// newTestProfile returns a profile with the given env and init-script
func newTestProfile(name string, env config.Envs, initScript interface{}) *config.NamedProfile {
	p := &config.NamedProfile{Name: name, Profile: config.NewProfile()}
	p.Env = env
	p.InitScript = initScript
	return p
}

// newTestShell returns a ShellCommand with empty stdin and captured output
func newTestShell() (*ShellCommand, *bytes.Buffer, *bytes.Buffer) {
	var stdout, stderr bytes.Buffer
	sc := NewShellCommand()
	sc.Stdin = strings.NewReader("")
	sc.Stdout = &stdout
	sc.Stderr = &stderr
	return sc, &stdout, &stderr
}

func TestExecute(t *testing.T) {
	env := config.Envs{{Name: "meow", Value: "woof"}}

	tests := []struct {
		name       string
		cmd        []string
		profile    *config.NamedProfile
		skipInit   bool
		wantErr    bool
		wantStdout string
	}{
		{
			name:       "runs the command with the profile env",
			cmd:        []string{"sh", "-c", "echo $meow"},
			profile:    newTestProfile("my-profile", env, nil),
			wantStdout: "woof\n",
		},
		{
			name:    "returns the command's error",
			cmd:     []string{"cat", "/not-existing-dir/not-existing-file"},
			profile: newTestProfile("my-profile", env, nil),
			wantErr: true,
		},
		{
			name:    "empty command",
			cmd:     []string{""},
			profile: newTestProfile("my-profile", env, nil),
			wantErr: true,
		},
		{
			name:       "skip-init does not run a failing init-script",
			cmd:        []string{"echo", "hello"},
			profile:    newTestProfile("my-profile", nil, "exit 1"),
			skipInit:   true,
			wantStdout: "hello\n",
		},
		{
			name:    "a failing init-script stops the command",
			cmd:     []string{"echo", "hello"},
			profile: newTestProfile("my-profile", nil, "exit 1"),
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sc, stdout, _ := newTestShell()
			err := sc.Execute(tt.cmd, tt.profile, tt.skipInit)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantStdout, stdout.String())
		})
	}
}

func TestStartShell(t *testing.T) {
	tests := []struct {
		name       string
		shell      string
		profile    *config.NamedProfile
		skipInit   bool
		wantErr    bool
		wantStderr string
	}{
		{
			name:    "starts the shell with the profile env",
			shell:   "/bin/sh",
			profile: newTestProfile("my-profile", config.Envs{{Name: "meow", Value: "woof"}}, nil),
		},
		{
			name:    "profile without env",
			shell:   "/bin/sh",
			profile: newTestProfile("", nil, nil),
		},
		{
			name:    "falls back to /bin/sh when SHELL is empty",
			shell:   "",
			profile: newTestProfile("my-profile", nil, nil),
		},
		{
			name:       "a failing init-script is reported on stderr",
			shell:      "/bin/sh",
			profile:    newTestProfile("my-profile", nil, "exit 1"),
			wantErr:    true,
			wantStderr: "init-script error",
		},
		{
			name:     "skip-init does not run a failing init-script",
			shell:    "/bin/sh",
			profile:  newTestProfile("my-profile", nil, "exit 1"),
			skipInit: true,
		},
		{
			name:       "a failing value is reported on stderr",
			shell:      "/bin/sh",
			profile:    newTestProfile("my-profile", config.Envs{{Name: "TEST_SUBST_3", Value: "$(this-is-error)"}}, nil),
			wantErr:    true,
			wantStderr: "error processing value of TEST_SUBST_3",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// github action has no default SHELL
			t.Setenv("SHELL", tt.shell)
			sc, stdout, stderr := newTestShell()

			err := sc.StartShell(tt.profile, tt.skipInit)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, stderr.String(), tt.wantStderr)
				return
			}
			require.NoError(t, err)
			assert.NotEmpty(t, stdout.String(), "prints the start and end messages")
			assert.Empty(t, stderr.String())
		})
	}
}

func TestParseEnvsHomeAndProfile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	// inside an envp shell ENVP_PROFILE is set, and the name would be nested
	t.Setenv(envpEnvVarKey, "")
	require.NoError(t, os.Unsetenv(envpEnvVarKey))

	envs := config.Envs{}
	envs.AddEnv("PATH", "~/.config")
	envs.AddEnv("HOME", "$HOME")
	require.NoError(t, parseEnvs(envs))

	got := appendEnvpProfile(envs.Strings(), "my-profile")
	assert.Contains(t, got, "PATH="+home+"/.config", "~ is expanded")
	assert.Contains(t, got, "HOME="+home, "$HOME is expanded")
	assert.Contains(t, got, envpEnvVarKey+"=my-profile", "the profile name is added")
}

func TestParseEnvsReferences(t *testing.T) {
	envs := config.Envs{}
	envs.AddEnv("VAR1", "VAL_1")
	envs.AddEnv("VAR2", "$VAR1")
	envs.AddEnv("VAR3", "my-$VAR2")
	envs.AddEnv("TEST_SUBST_1", "$(echo hello)")
	envs.AddEnv("TEST_SUBST_2", "$(echo $VAR1)")
	envs.AddEnv("TEST_SUBST_3", "$(this-is-error)")

	err := parseEnvs(envs)
	assert.Error(t, err, "the failing substitution is reported")

	got := envs.Strings()
	for _, want := range []string{
		"VAR2=VAL_1",
		"VAR3=my-VAL_1",
		"TEST_SUBST_1=hello",
		"TEST_SUBST_2=VAL_1",
		"TEST_SUBST_3=$(this-is-error)", // a failing value is kept as written
	} {
		assert.Contains(t, got, want)
	}
}

func TestExecuteInitScript(t *testing.T) {
	tests := []struct {
		name       string
		profile    *config.NamedProfile
		wantErr    bool
		wantStdout string
	}{
		{
			name:       "single script",
			profile:    newTestProfile("my-profile", nil, `echo "hello world"`),
			wantStdout: "hello world\n",
		},
		{
			name: "multi-line script",
			profile: newTestProfile("my-profile", nil, `
			if [ 1 -gt 0 ]; then
				echo "hello world"
			else
				echo "wrong~"
			fi
			`),
			wantStdout: "hello world\n",
		},
		{
			name:       "script reads the profile env",
			profile:    newTestProfile("my-profile", config.Envs{{Name: "MY_VAR", Value: "MY_VAL"}}, "echo $MY_VAR"),
			wantStdout: "MY_VAL\n",
		},
		{
			name: "runs every run entry in order and ignores other keys",
			profile: newTestProfile("my-profile", nil, []interface{}{
				map[string]interface{}{"run": "echo meow-1"},
				map[string]interface{}{"run": "echo meow-2"},
				map[string]interface{}{"something-else": "echo meow-3"},
			}),
			wantStdout: "meow-1\nmeow-2\n",
		},
		{
			name: "stops at the first failing script",
			profile: newTestProfile("my-profile", nil, []interface{}{
				map[string]interface{}{"run": "echo first"},
				map[string]interface{}{"run": "exit 3"},
				map[string]interface{}{"run": "echo never"},
			}),
			wantErr:    true,
			wantStdout: "first\n",
		},
		{
			name:    "nil profile does nothing",
			profile: nil,
		},
		{
			name:    "empty script does nothing",
			profile: newTestProfile("my-profile", nil, ""),
		},
		{
			name:    "no script does nothing",
			profile: newTestProfile("my-profile", nil, nil),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sc, stdout, _ := newTestShell()
			err := sc.executeInitScript(tt.profile)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.wantStdout, stdout.String())
		})
	}
}

func TestAppendEnvpProfile(t *testing.T) {
	tests := []struct {
		name    string
		current string // ENVP_PROFILE already in the environment, "" for none
		want    string
	}{
		{name: "first profile", current: "", want: "profile-2"},
		{name: "nested profile", current: "profile-1", want: "profile-1 > profile-2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// t.Setenv restores the variable after the test
			t.Setenv(envpEnvVarKey, tt.current)
			if tt.current == "" {
				require.NoError(t, os.Unsetenv(envpEnvVarKey))
			}
			got := appendEnvpProfile(nil, "profile-2")
			assert.Contains(t, got, fmt.Sprintf("%s=%s", envpEnvVarKey, tt.want))
		})
	}
}
