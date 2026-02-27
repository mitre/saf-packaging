package cmd

import (
	"fmt"

	"github.com/mitre/heimdall-cli/internal/version"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// NewRootCmd creates the root command. Using a constructor (not package-level var)
// so each test gets a fresh command tree.
func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "heimdall-cli",
		Short:         "Admin tool for Heimdall Server RPM installations",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       fmt.Sprintf("%s (commit %s, built %s)", version.Version, version.Commit, version.Date),
	}

	// Global persistent flags
	pf := root.PersistentFlags()
	pf.String("db-host", "localhost", "Database host")
	pf.Int("db-port", 5432, "Database port")
	pf.String("db-user", "postgres", "Database user")
	pf.String("db-password", "", "Database password")
	pf.String("db-name", "heimdall-server-production", "Database name")
	pf.BoolP("verbose", "v", false, "Verbose output")
	pf.String("config", "", "Config file path")

	// Bind to viper with HEIMDALL_ prefix
	viper.SetEnvPrefix("HEIMDALL")
	viper.AutomaticEnv()

	_ = viper.BindPFlag("db-host", pf.Lookup("db-host"))
	_ = viper.BindPFlag("db-port", pf.Lookup("db-port"))
	_ = viper.BindPFlag("db-user", pf.Lookup("db-user"))
	_ = viper.BindPFlag("db-password", pf.Lookup("db-password"))
	_ = viper.BindPFlag("db-name", pf.Lookup("db-name"))
	_ = viper.BindPFlag("verbose", pf.Lookup("verbose"))

	root.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		cfgFile, _ := cmd.Flags().GetString("config")
		return initConfig(cfgFile)
	}

	// Register all subcommands
	root.AddCommand(NewSetupCmd(nil))
	root.AddCommand(NewStatusCmd(nil))
	root.AddCommand(NewConfigCmd(nil))
	root.AddCommand(NewBackupCmd(nil))
	root.AddCommand(NewRestoreCmd(nil))
	root.AddCommand(NewResetPasswordCmd(nil))
	root.AddCommand(NewStartCmd(nil))
	root.AddCommand(NewStopCmd(nil))
	root.AddCommand(NewRestartCmd(nil))
	root.AddCommand(NewLogsCmd(nil))
	root.AddCommand(NewDiagCmd(nil))
	root.AddCommand(NewSetPortCmd(nil))
	root.AddCommand(NewAddCertCmd(nil))

	return root
}

func initConfig(cfgFile string) error {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.SetConfigName("heimdall-cli")
		viper.SetConfigType("yaml")
		viper.AddConfigPath("/etc/heimdall-server")
		viper.AddConfigPath("$HOME/.heimdall")
		viper.AddConfigPath(".")
	}
	// Config file is optional
	_ = viper.ReadInConfig()
	return nil
}

// Execute runs the root command.
func Execute() error {
	return NewRootCmd().Execute()
}
