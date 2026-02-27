package cmd

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// ConfigRunner implements the config get/set/list subcommands.
type ConfigRunner struct {
	Env       EnvManager
	Out       io.Writer
	ErrOut    io.Writer
	CheckRoot func() error
}

// NewConfigCmd creates the "config" command with get/set/list subcommands.
func NewConfigCmd(runner *ConfigRunner) *cobra.Command {
	if runner == nil {
		runner = &ConfigRunner{
			Env:       NewFileEnvManager(),
			CheckRoot: requireRoot,
		}
	}
	cmd := &cobra.Command{
		Use:   "config",
		Short: "View or modify backend.env configuration",
	}

	cmd.AddCommand(newConfigListCmd(runner))
	cmd.AddCommand(newConfigGetCmd(runner))
	cmd.AddCommand(newConfigSetCmd(runner))

	return cmd
}

func newConfigListCmd(runner *ConfigRunner) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "Show all known config keys grouped by category",
		RunE: func(cmd *cobra.Command, args []string) error {
			if runner.Out == nil {
				runner.Out = cmd.OutOrStdout()
			}
			if runner.ErrOut == nil {
				runner.ErrOut = cmd.ErrOrStderr()
			}
			return runner.List()
		},
	}
}

func newConfigGetCmd(runner *ConfigRunner) *cobra.Command {
	return &cobra.Command{
		Use:   "get <key>",
		Short: "Show the value of a config key",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if runner.Out == nil {
				runner.Out = cmd.OutOrStdout()
			}
			if runner.ErrOut == nil {
				runner.ErrOut = cmd.ErrOrStderr()
			}
			return runner.Get(args[0])
		},
	}
}

func newConfigSetCmd(runner *ConfigRunner) *cobra.Command {
	return &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Set a config key (requires root)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if runner.Out == nil {
				runner.Out = cmd.OutOrStdout()
			}
			if runner.ErrOut == nil {
				runner.ErrOut = cmd.ErrOrStderr()
			}
			return runner.Set(args[0], args[1])
		},
	}
}

// List shows all config keys grouped by category.
func (r *ConfigRunner) List() error {
	for _, cat := range SortedCategories() {
		keys := KeysForCategory(cat.ID)
		if len(keys) == 0 {
			continue
		}
		fmt.Fprintln(r.Out, cat.Label)
		for _, k := range keys {
			entry := ConfigSchema[k]
			line := fmt.Sprintf("  %s  %s", k, entry.Description)
			if entry.Default != "" {
				line += fmt.Sprintf("  [%s]", entry.Default)
			}
			fmt.Fprintln(r.Out, line)
		}
		fmt.Fprintln(r.Out)
	}
	return nil
}

// Get shows the value of a single key.
func (r *ConfigRunner) Get(key string) error {
	env, err := r.Env.ReadEnv()
	if err != nil {
		return err
	}

	val, ok := env[key]
	if !ok {
		if entry, exists := ConfigSchema[key]; exists {
			fmt.Fprintf(r.ErrOut, "Key not found: %s\n", key)
			fmt.Fprintf(r.ErrOut, "  Description: %s\n", entry.Description)
			fmt.Fprintf(r.ErrOut, "  Default: %s\n", entry.Default)
		}
		return fmt.Errorf("key not found: %s", key)
	}

	display := val
	if IsSecret(key) {
		display = MaskSecret(val)
	}
	fmt.Fprintf(r.Out, "%s=%s\n", key, display)

	if entry, exists := ConfigSchema[key]; exists {
		fmt.Fprintf(r.Out, "  %s\n", entry.Description)
	}
	return nil
}

// Set updates a config key after validation.
func (r *ConfigRunner) Set(key, value string) error {
	if r.CheckRoot != nil {
		if err := r.CheckRoot(); err != nil {
			return err
		}
	}
	if err := ValidateValue(key, value); err != nil {
		return err
	}

	if err := r.Env.WriteEnvKey(key, value); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	display := value
	if IsSecret(key) {
		display = MaskSecret(value)
	}
	fmt.Fprintf(r.Out, "Set %s=%s\n", key, display)
	fmt.Fprintf(r.Out, "Restart to apply: sudo systemctl restart %s\n", ServiceName)
	return nil
}

