package shell

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/fatih/color"
	"github.com/sunggun-yu/envp/internal/config"
)

// TODO: refactoring, cleanup
// TODO: considering of using context
// TODO: poc of using forkExec and handling sigs, notifying sigs via channel and so on.

const envpEnvVarKey = "ENVP_PROFILE"

// ShellCommand is struct of shell command.
type ShellCommand struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
	// ExtraEnv is added to the environment of every command, before the
	// profile's env, so a profile can still override it
	ExtraEnv []string
}

// NewShellCommand create ShellCommand with os stdin, stdout, and stderr as default
func NewShellCommand() *ShellCommand {
	return &ShellCommand{
		Stdin:  os.Stdin,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}
}

// Execute executes given command
func (s *ShellCommand) Execute(cmd []string, profile *config.NamedProfile, skipInitScript bool) error {
	return s.execCommand(cmd[0], cmd, profile, skipInitScript)
}

// StartShell runs default shell of user to create new shell session
func (s *ShellCommand) StartShell(profile *config.NamedProfile, skipInitScript bool) error {
	sh := os.Getenv("SHELL")

	// use /bin/sh if SHELL is not set
	if sh == "" {
		sh = "/bin/sh"
	}

	// TODO: do some template
	// print start of session message
	s.Stdout.Write([]byte(fmt.Sprintln(color.GreenString("Starting ENVP session..."), color.RedString(profile.Name))))
	s.Stdout.Write([]byte(fmt.Sprintln("> press ctrl+d or type exit to close session")))

	// execute the command
	err := s.execCommand(sh, []string{sh, "-c", sh}, profile, skipInitScript)
	if err != nil {
		s.Stderr.Write([]byte(fmt.Sprintln(color.MagentaString(err.Error()))))
	}

	// TODO: do some template
	// print end of session message
	s.Stdout.Write([]byte(fmt.Sprintln(color.GreenString("ENVP session closed..."), color.RedString(profile.Name))))

	return err
}

// execCommand executes the os/exec Command with environment variables injection
func (s *ShellCommand) execCommand(argv0 string, argv []string, profile *config.NamedProfile, skipInitScript bool) error {
	// first arg should be the command to execute
	// check if command can be found in the PATH
	binary, err := exec.LookPath(argv0)
	if err != nil {
		return err
	}

	// TODO: refactor and make this clear separation of parsing and command substitution
	err = parseEnvs(profile.Env)
	if err != nil {
		return err
	}

	// create command for binary
	cmd := s.createCommand(&profile.Env, binary)
	// set args
	cmd.Args = argv
	// set ENVP_PROFILE
	cmd.Env = appendEnvpProfile(cmd.Env, profile.Name)

	if !skipInitScript {
		// run init-script
		if err := s.executeInitScript(profile); err != nil {
			return err
		}
	}

	// run command
	if err := cmd.Run(); err != nil {
		return err
	}

	return nil
}

// executeInitScript executes the initial script for the shell
func (s *ShellCommand) executeInitScript(profile *config.NamedProfile) error {
	// Return if profile or init-script is empty
	if profile == nil || profile.InitScript == nil {
		return nil
	}

	// loop and run init script in order
	for _, initScript := range profile.InitScripts() {
		cmd := s.createCommand(&profile.Env, "/bin/sh", "-c", initScript)
		err := cmd.Run()
		if err != nil {
			return fmt.Errorf("init-script error: %w", err)
		}
	}
	return nil
}

// createCommand creates an *exec.Cmd instance configured with the provided command, arguments,
// environment variables, and associates Stdin, Stdout, and Stderr with the ShellCommand instance.
func (s *ShellCommand) createCommand(envs *config.Envs, cmd string, arg ...string) *exec.Cmd {

	c := exec.Command(cmd, arg...)
	c.Stdin = s.Stdin
	c.Stdout = s.Stdout
	c.Stderr = s.Stderr

	// init command Env with os.Environ()
	c.Env = append(os.Environ(), s.ExtraEnv...)
	// append config Envs to command
	c.Env = append(c.Env, envs.Strings()...)

	return c
}

// valueDelimiter ends the here-document that parseEnvs feeds the value through.
// it is unlikely to appear alone on a line in a value.
const valueDelimiter = "__ENVP_END_OF_VALUE__"

// parseEnvs resolves Env values with the shell, in order. a value is fed to the
// shell as an unquoted here-document, so $VAR, ${VAR}, $(...) and backticks are
// expanded while whitespace, quotes, globs and characters such as ; | > are
// kept as they are. a leading ~ is expanded to the home directory.
func parseEnvs(envs config.Envs) (errs error) {
	for _, e := range envs {
		script := fmt.Sprintf("%s <<%s\n%s\n%s\n", catPath(), valueDelimiter, e.Value, valueDelimiter)
		cmd := exec.Command("/bin/sh", "-c", script)
		// append envs to cmd that runs command substitution as well to support the case that reuse env var as ref with substitution
		cmd.Env = os.Environ()
		cmd.Env = append(cmd.Env, envs.Strings()...)

		// a failing command substitution does not fail the script. it produces
		// empty output, which is reported below
		output, _ := cmd.Output()
		// trim new lines from result
		result := strings.TrimRight(string(output), "\r\n")
		// use os.ExpandEnv to replace all the ${var} or $var in the string according to the values of the current environment variables.
		// it resolves a reference to a variable that is defined later in the profile
		result = os.ExpandEnv(result)
		result = expandHome(result)

		if len(e.Value) > 0 && len(result) == 0 {
			// join errors
			errs = errors.Join(errs, fmt.Errorf("[envp] error processing value of %s: %s", e.Name, e.Value))
		} else {
			e.Value = result
		}
	}
	return errs
}

// catPath returns the path of cat from envp's own PATH, since a profile may
// set its own PATH for the shell that resolves the values
func catPath() string {
	if p, err := exec.LookPath("cat"); err == nil {
		return p
	}
	return "cat"
}

// expandHome replaces a leading ~ with the home directory, as a shell does for
// an unquoted word
func expandHome(v string) string {
	if v != "~" && !strings.HasPrefix(v, "~/") {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return v
	}
	return home + v[1:]
}

// appendEnvpProfile set ENVP_PROFILE env var to leverage profile info in the shell prompt, such as starship.
func appendEnvpProfile(envs []string, profile string) []string {
	// Check if the environment variable already has a value
	if value, exists := os.LookupEnv(envpEnvVarKey); exists {
		// Append the profile if it is already set
		// conjunction with the previous value with ">" to indicate profiles are nested
		envs = append(envs, fmt.Sprintf("%s=%s > %s", envpEnvVarKey, value, profile))
	} else {
		envs = append(envs, fmt.Sprintf("%s=%s", envpEnvVarKey, profile))
	}
	return envs
}
