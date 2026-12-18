package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/sunggun-yu/envp/internal/config"
	"github.com/sunggun-yu/envp/internal/shell"
)

var (
	configFile     *config.ConfigFile                     // ConfigFile instance that is shared across the sub-commands
	configFileName string                                 // fallback config path; empty means the XDG and ~/.config lookup
	configFlag     string                                 // value of the global --config flag
	rootCmd        = rootCommand(shell.NewShellCommand()) // root command with default setup of shell command
)

// init
func init() {
	cobra.OnInitialize(initConfig)
}

// envConfig is ENVP_CONFIG as envp was started with. initConfig sets the
// variable for child processes, so later reads of it in the same process (the
// in-process tests) must not see that value
var envConfig = os.Getenv(config.EnvConfigKey)

// initConfig initialize the config file. a config that can't be loaded is
// not an error here: the commands that read it report the error, and the ones
// that don't (version, completion, config path) still run
func initConfig() {
	_ = loadConfig()
}

// loadConfig resolves the config path, loads the file and exports its path as
// ENVP_CONFIG, so every process envp starts (value substitution, init-scripts,
// the command, the start shell) and a nested envp read the same file. a
// profile can still override ENVP_CONFIG, since its env is added after
// os.Environ(). when the file can't be used, configFile reports the error on
// every read and write
func loadConfig() (err error) {
	lookup := config.DefaultPathLookup(configFlag)
	lookup.Default = configFileName
	lookup.Getenv = func(k string) string {
		if k == config.EnvConfigKey {
			return envConfig
		}
		return os.Getenv(k)
	}
	path := config.ResolvePath(lookup)
	defer func() {
		if err != nil {
			configFile = config.UnavailableConfigFile(path, err)
		}
	}()

	// a path the user typed must exist: creating it would turn a typo into an
	// empty config. only the default location is still created, as in 1.x
	if configFlag != "" || envConfig != "" {
		if _, err := os.Stat(path); err != nil {
			if os.IsNotExist(err) {
				return fmt.Errorf("config file %s does not exist", path)
			}
			return err
		}
	}

	cfg, err := config.NewConfigFile(path)
	if err != nil {
		return err
	}
	configFile = cfg
	return os.Setenv(config.EnvConfigKey, cfg.Name())
}

// Execute execute the root command and sub commands
func Execute() {
	if code := handleError(rootCmd.ErrOrStderr(), rootCmd.Execute()); code != 0 {
		os.Exit(code)
	}
}

// handleError prints err and returns the exit code envp should exit with.
// when the command envp ran fails, envp exits with that command's exit code and
// prints nothing, since the command already reported its own error.
// killed by signal n exits 128+n and a command that isn't found exits 127,
// following shell conventions. any other error exits 1.
func handleError(w io.Writer, err error) int {
	if err == nil {
		return 0
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		// an error that wraps the exit status, such as a failed init-script,
		// still needs a message to say what failed
		if _, direct := err.(*exec.ExitError); !direct {
			fmt.Fprintln(w, "Error:", err)
		}
		if ws, ok := exitErr.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			return 128 + int(ws.Signal())
		}
		return exitErr.ExitCode()
	}

	fmt.Fprintln(w, "Error:", err)
	if errors.Is(err, exec.ErrNotFound) {
		return 127
	}
	return 1
}

// SetVersion set the version of command
func SetVersion(version string) {
	rootCmd.Version = version
}

// example of add command
func cmdExampleRoot() string {
	return `
  # run command with selected environment variable profile.
  # (example is assuming HTTPS_PROXY is set in the profile)
  envp use profile
  envp -- kubectl cluster-info
  envp -- kubectl get pods
  
  # specify env var profile to use
  envp profile-name -- kubectl get namespaces

	# skip init-script
  envp profile-name --skip-init -- kubectl get namespaces
  `
}

// flags struct for start command
type rootFlags struct {
	skipInitScript bool
}

// rootCommand sets environment variable and execute command line
func rootCommand(sh *shell.ShellCommand) *cobra.Command {

	// add flags
	var flags rootFlags

	cmd := &cobra.Command{
		Use:               "envp profile-name [flags] -- [command line to execute, e.g. kubectl]",
		Short:             "ENVP is cli wrapper that sets environment variables by profile when you execute the command line",
		SilenceUsage:      true,
		SilenceErrors:     true, // errors are printed by Execute, which also sets the exit code
		Example:           cmdExampleRoot(),
		ValidArgsFunction: validArgsProfileList,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 && cmd.ArgsLenAtDash() < 0 {
				return fmt.Errorf("command should start after --")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			// no profile and no command: show the help and exit 0
			if len(args) == 0 {
				return cmd.Help()
			}

			var cfg *config.Config
			var profile *config.NamedProfile
			var command []string
			var err error

			cfg, err = configFile.Read()
			if err != nil {
				return err
			}

			/*
				envp -- command         : ArgsLenAtDash == 0
				envp profile -- command : ArgsLenAtDash == 1
			*/
			switch {
			case cmd.ArgsLenAtDash() == 0:
				profile, err = defaultProfile(cmd, cfg)
				command = args
			case cmd.ArgsLenAtDash() > 0:
				profile, err = cfg.Profile(args[0])
				// only args after double dash "--"" should be considered as command
				command = args[cmd.ArgsLenAtDash():]
			}
			if err != nil {
				checkErrorAndPrintCommandExample(cmd, err)
				return err
			}

			// Execute command
			if err := sh.Execute(command, profile, flags.skipInitScript); err != nil {
				return err
			}
			return nil
		},
	}

	cmd.Flags().BoolVarP(&flags.skipInitScript, "skip-init", "s", false, `Skip running initialization scripts from the profile's "init-script"`)
	cmd.PersistentFlags().StringVarP(&configFlag, "config", "c", "", "config file to use (default $ENVP_CONFIG, then $XDG_CONFIG_HOME/envp/config.yaml, then ~/.config/envp/config.yaml)")

	return cmd
}
