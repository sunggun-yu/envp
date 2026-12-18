package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(configCommand())
}

// configCommand groups commands about the config file itself
func configCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Inspect the envp config file",
	}
	cmd.AddCommand(configPathCommand())
	return cmd
}

// configPathCommand prints the path of the config file envp uses
func configPathCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "path",
		Short: "Print the path of the config file in use",
		Long: `Print the absolute path of the config file envp reads and writes.

The file is chosen in this order:
  1. --config <path>
  2. ENVP_CONFIG
  3. $XDG_CONFIG_HOME/envp/config.yaml (unless only ~/.config/envp/config.yaml exists)
  4. ~/.config/envp/config.yaml`,
		Example: `
  # the file envp uses by default
  envp config path

  # open the config in your editor
  $EDITOR "$(envp config path)"`,
		Args: cobra.NoArgs,
		// print the path even when the file can't be used, since this is
		// how to find out which file a stale ENVP_CONFIG points at
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintln(cmd.OutOrStdout(), configFile.Name())
			return configFile.Err()
		},
	}
}
