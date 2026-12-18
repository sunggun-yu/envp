package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/sunggun-yu/envp/internal/prompt"
)

func init() {
	rootCmd.AddCommand(deleteCommand())
}

// example of delete command
func cmdExampleDelete() string {
	return `
  envp delete profile
  envp del another-profile
  envp delete profile --yes
  `
}

// deleteCommand delete/remove environment variable profile and it's envionment variables from the config file
func deleteCommand() *cobra.Command {
	var force bool
	var yes bool
	cmd := &cobra.Command{
		Use:               "delete profile-name",
		Short:             "Delete environment variable profile",
		Aliases:           []string{"del"},
		SilenceUsage:      true,
		Example:           cmdExampleDelete(),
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
			profile, err := currentProfile(cmd, cfg, args)
			if err != nil {
				checkErrorAndPrintCommandExample(cmd, err)
				return err
			}

			// without --yes, a person has to confirm. fail rather than wait for an
			// answer that a script or agent can't give
			if !yes && !isInteractive(cmd.InOrStdin()) {
				return fmt.Errorf("refusing to delete profile %s without confirmation: stdin is not a terminal. use --yes to delete without asking", profile.Name)
			}

			// set default="" if default profile is being deleted
			if profile.IsDefault {
				cfg.SetDefault("")
				cmd.PrintErrln(color.YellowString("WARN: You are deleting default profile '%s'. please set default profile once it is deleted", profile.Name))
			}

			if !yes {
				// ask y/n decision before proceed delete
				prompt := prompt.NewPromptConfirm(fmt.Sprintf("Delete profile %s", color.RedString(profile.Name)))
				// set cmd's  in or stdin into prompt
				prompt.SetIn(cmd.InOrStdin())
				// ask on stderr so stdout stays clean
				prompt.SetOut(cmd.ErrOrStderr())
				if !prompt.Prompt() {
					fmt.Fprintln(cmd.OutOrStdout(), "Cancelled")
					return nil
				}
			}

			cfg.DeleteProfile(profile.Name)
			if err := configFile.Save(); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Profile", profile.Name, "deleted successfully")
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "delete without asking for confirmation")
	cmd.Flags().BoolVar(&force, "force", false, "save even if the config file has anchors, comments or extra top-level keys that saving drops")
	return cmd
}
