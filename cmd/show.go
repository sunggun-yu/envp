package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
)

// flags struct for show command
type showFlags struct {
	export bool
}

func init() {
	rootCmd.AddCommand(showCommand())
}

// example of show command
func cmdExampleShow() string {
	return `
  # print a profile's environment variables
  envp show profile-name

  # print them as export statements
  envp show profile-name --export
  envp show profile-name -e

  # show the default profile (deprecated: name the profile instead)
  envp show
  `
}

// showCommand prints out all the environment variables of profile
func showCommand() *cobra.Command {

	var flags showFlags

	cmd := &cobra.Command{
		Use:               "show profile-name [flags]",
		Short:             "Print the environment variables of profile",
		SilenceUsage:      true,
		ValidArgsFunction: validArgsProfileList,
		Example:           cmdExampleShow(),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := configFile.Read()
			if err != nil {
				return err
			}
			profile, err := currentProfile(cmd, cfg, args)
			if err != nil {
				checkErrorAndPrintCommandExample(cmd, err)
				return err
			}

			out := cmd.OutOrStdout()
			if flags.export {
				// stdout must hold only shell code, so `eval $(envp show --export)` works
				// with or without quotes. the usage hint is shown only when a person is
				// looking at the output directly, and it goes to stderr.
				if isTerminal(out) {
					cmd.PrintErrln("# profile:", profile.Name)
					cmd.PrintErrln("# export env vars of the profile with: eval \"$(envp show", profile.Name, "--export)\"")
				}
				for _, e := range profile.Env {
					fmt.Fprintf(out, "export %s=%s;\n", e.Name, quoteExportValue(e.Value))
				}
				return nil
			}

			fmt.Fprintln(out, "# profile:", profile.Name)
			for _, e := range profile.Env {
				fmt.Fprintln(out, fmt.Sprint(e.Name, "=", e.Value))
			}
			return nil
		},
	}

	cmd.Flags().BoolVarP(&flags.export, "export", "e", false, "show env vars with export command")
	return cmd
}

// quoteExportValue wraps a value in double quotes for an export statement.
// double quotes keep spaces and glob characters intact while still letting
// the shell expand $VAR and $(...) references, as profile values expect.
func quoteExportValue(v string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	return `"` + r.Replace(v) + `"`
}

// isTerminal reports whether w is a terminal. it is a variable so tests can
// simulate a terminal.
var isTerminal = func(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && isFileTerminal(f)
}

// isInteractive reports whether a person can answer a prompt on r. a file such
// as os.Stdin must be a terminal. any other reader, such as the buffer a test
// sets with cmd.SetIn, is read as it is.
func isInteractive(r io.Reader) bool {
	f, ok := r.(*os.File)
	return !ok || isFileTerminal(f)
}

func isFileTerminal(f *os.File) bool {
	return isatty.IsTerminal(f.Fd()) || isatty.IsCygwinTerminal(f.Fd())
}
