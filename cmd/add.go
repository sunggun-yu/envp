package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"github.com/sunggun-yu/envp/internal/config"
	"github.com/sunggun-yu/envp/schema"
)

// flags struct for add command
type addFlags struct {
	desc    string
	env     []string
	from    string
	merge   bool
	replace bool
}

// init
func init() {
	rootCmd.AddCommand(addCommand())
}

// example of add command
func cmdExampleAdd() string {
	return `
  envp add my-proxy \
    -d 'profile desc' \
    -e 'VAR=VAL' \
    -e HTTPS_PROXY=http://some-proxy:3128 \
    -e 'NO_PROXY=127.0.0.1,localhost' \
    -e 'DOCKER_HOST=ssh://myuser@some-server'

  envp add my-proxy --from snippet.yaml
  envp add my-proxy --from - --merge < snippet.yaml
  envp add --from profiles.yaml --replace
  `
}

// addCommand add/create environment variable profile and it's envionment variables in the config file
func addCommand() *cobra.Command {
	var force bool
	// add flags
	var flags addFlags

	// add command
	cmd := &cobra.Command{
		Use:          "add [profile-name]",
		Short:        "Add environment variable profile",
		SilenceUsage: true,
		Example:      cmdExampleAdd(),
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) > 1 {
				return fmt.Errorf("space is not allowed for the profile name")
			}
			if cmd.Flags().Changed("from") {
				return nil
			}
			if err := arg0AsProfileName()(cmd, args); err != nil {
				return err
			}
			return arg0ExistingProfile()(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if flags.merge && flags.replace {
				return fmt.Errorf("--merge and --replace cannot be used together")
			}
			if cmd.Flags().Changed("from") {
				return runAddFrom(cmd, args, flags)
			}
			if flags.merge || flags.replace {
				return fmt.Errorf("--merge and --replace require --from")
			}
			if !cmd.Flags().Changed("env") {
				return fmt.Errorf(`required flag(s) "env" not set`)
			}

			cfg, err := configFile.Read()
			if err != nil {
				return err
			}
			if !force {
				if err := configFile.CheckRewritable(); err != nil {
					return err
				}
			}

			name := args[0]
			profile := config.Profile{
				Desc: flags.desc,
				Env:  []*config.Env{},
			}
			envs, err := config.ParseEnvFlagToEnv(flags.env)
			if err != nil {
				return err
			}
			profile.Env = envs

			// set profile. a missing default stays missing: default is
			// deprecated, so a new profile must be named to run it
			cfg.SetProfile(name, profile)

			if err := configFile.Save(); err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), "Profile", name, "added successfully")

			return nil
		},
	}

	cmd.Flags().StringVarP(&flags.desc, "desc", "d", "", "description of profile")
	cmd.Flags().StringArrayVarP(&flags.env, "env", "e", []string{}, "'VAR=VAL' format of string")
	cmd.Flags().StringVar(&flags.from, "from", "", "read a profile body or profiles: map YAML snippet from file, or - for stdin")
	cmd.Flags().BoolVar(&flags.merge, "merge", false, "merge snippet into an existing profile")
	cmd.Flags().BoolVar(&flags.replace, "replace", false, "replace an existing profile with snippet")
	cmd.Flags().BoolVar(&force, "force", false, "save even if the config file has anchors, comments or extra top-level keys that saving drops")
	return cmd
}

func runAddFrom(cmd *cobra.Command, args []string, flags addFlags) error {
	if cmd.Flags().Changed("env") || cmd.Flags().Changed("desc") {
		return fmt.Errorf("--from cannot be combined with --env or --desc")
	}
	if flags.from == "" {
		return fmt.Errorf("--from requires a file path or - for stdin")
	}

	var snippet []byte
	var err error
	if flags.from == "-" {
		snippet, err = io.ReadAll(cmd.InOrStdin())
	} else {
		snippet, err = os.ReadFile(flags.from)
	}
	if err != nil {
		return err
	}

	existing, err := configFile.ReadBytes()
	if err != nil {
		return err
	}

	mode := config.AddModeCreate
	if flags.merge {
		mode = config.AddModeMerge
	} else if flags.replace {
		mode = config.AddModeReplace
	}

	var profileName string
	if len(args) == 1 {
		profileName = args[0]
	}

	updated, err := config.ApplySnippet(existing, snippet, profileName, mode)
	if err != nil {
		return err
	}

	if err := configFile.WriteBytes(updated, schema.Validate); err != nil {
		return err
	}

	if profileName != "" {
		fmt.Fprintln(cmd.OutOrStdout(), "Profile", profileName, "added successfully")
	} else {
		fmt.Fprintln(cmd.OutOrStdout(), "Profiles added successfully")
	}
	return nil
}
