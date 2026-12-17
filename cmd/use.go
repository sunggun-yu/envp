package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(useCommand())
}

// example of use command
func cmdExampleUse() string {
	return `
  # set default profile to profile-name
  envp use profile-name
  
  # env vars in the default profile will be set during command execution
  envp -- kubectl get pods
  `
}

// add command
func useCommand() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:          "use profile-name",
		Short:        "Set default environment variable profile",
		SilenceUsage: true,
		Args: cobra.MatchAll(
			arg0AsProfileName(),
		),
		Example:           cmdExampleUse(),
		ValidArgsFunction: validArgsProfileList,
		RunE: func(cmd *cobra.Command, args []string) error {

			cfg, err := configFile.Read()
			if err != nil {
				return err
			}
			if !force {
				if err := configFile.CheckRewritable(); err != nil {
					return err
				}
			}
			profile, err := currentProfile(cfg, args)
			if err != nil {
				checkErrorAndPrintCommandExample(cmd, err)
				return err
			}
			// just exit if selected profile is already default
			if profile.IsDefault {
				fmt.Fprintln(cmd.OutOrStdout(), "Profile", profile.Name, "is already set as default")
				return nil
			}

			// set selected profile as default
			cfg.SetDefault(profile.Name)

			if err := configFile.Save(); err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), "Default profile is set to", color.GreenString(cfg.Default))

			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "save even if the config file has anchors, comments or extra top-level keys that saving drops")
	return cmd
}
