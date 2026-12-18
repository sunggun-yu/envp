package cmd

import (
	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/sunggun-yu/envp/internal/config"
)

// currentProfile returns the profile named by args[0], or the default profile
// when args is empty. using the default profile prints a deprecation warning
func currentProfile(cmd *cobra.Command, cfg *config.Config, args []string) (profile *config.NamedProfile, err error) {
	if len(args) > 0 {
		return cfg.Profile(args[0])
	}
	return defaultProfile(cmd, cfg)
}

// defaultProfile returns the default profile and warns that it is deprecated
func defaultProfile(cmd *cobra.Command, cfg *config.Config) (*config.NamedProfile, error) {
	profile, err := cfg.DefaultProfile()
	if err == nil {
		warnDefaultDeprecated(cmd)
	}
	return profile, err
}

// warnDefaultDeprecated prints a one-line warning on stderr: 2.0 removes the
// default profile, so every command will name its profile
func warnDefaultDeprecated(cmd *cobra.Command) {
	cmd.PrintErrln(color.YellowString("WARN: the default profile is deprecated and will be removed in envp 2.0. name the profile instead, e.g. envp <profile> -- <command>"))
}

// print command example
func printExample(cmd *cobra.Command) {
	cmd.PrintErrln("Example:")
	cmd.PrintErrln(cmd.Example)
}

// check the error type and print out command help for specific error types
func checkErrorAndPrintCommandExample(cmd *cobra.Command, err error) {
	switch err.(type) {
	case *config.DefaultProfileNotSetError:
		printExample(cmd)
	case *config.ProfileNameInputEmptyError:
		printExample(cmd)
	}
}

// configEnv returns the environment that points commands envp runs at the
// config file in use, so a nested envp reads the same file
func configEnv() []string {
	return []string{config.EnvConfigKey + "=" + configFile.Name()}
}
