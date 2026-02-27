package cmd

import (
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/spf13/cobra"
)

// SetPortRunner holds dependencies for the set-port command.
type SetPortRunner struct {
	Exec    ExecRunner
	Env     EnvManager
	Systemd SystemdRunner
	Out     io.Writer
	ErrOut  io.Writer
}

// Run executes the set-port logic.
func (r *SetPortRunner) Run(portStr string) error {
	p, err := strconv.Atoi(portStr)
	if err != nil || p < 1 || p > 65535 {
		return fmt.Errorf("port must be 1-65535")
	}

	env, err := r.Env.ReadEnv()
	if err != nil {
		return fmt.Errorf("failed to read env: %w", err)
	}
	oldPort := env["PORT"]
	if oldPort == "" {
		oldPort = "3000"
	}

	if err := r.Env.WriteEnvKey("PORT", portStr); err != nil {
		return fmt.Errorf("failed to update env: %w", err)
	}
	fmt.Fprintf(r.Out, "Config:    PORT=%s (was %s)\n", portStr, oldPort)

	// SELinux
	r.Exec.Run("semanage", "port", "-a", "-t", "heimdall_server_port_t", "-p", "tcp", portStr)
	r.Exec.Run("semanage", "port", "-m", "-t", "heimdall_server_port_t", "-p", "tcp", portStr)
	fmt.Fprintf(r.Out, "SELinux:   port %s registered\n", portStr)

	// firewalld
	r.Exec.Run("firewall-cmd", "--permanent", "--add-port="+portStr+"/tcp")
	r.Exec.Run("firewall-cmd", "--reload")
	fmt.Fprintf(r.Out, "firewalld: port %s opened\n", portStr)

	// Restart
	fmt.Fprintln(r.Out)
	fmt.Fprintln(r.Out, "Restarting service...")
	if err := r.Systemd.Restart(ServiceName); err != nil {
		return fmt.Errorf("failed to restart service: %w", err)
	}
	fmt.Fprintf(r.Out, "Done. Heimdall now listening on port %s.\n", portStr)

	return nil
}

// NewSetPortCmd creates the set-port command.
func NewSetPortCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "set-port <port>",
		Short: "Change the listen port (updates config, SELinux, firewalld)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if os.Geteuid() != 0 {
				return fmt.Errorf("this command requires root — use sudo")
			}

			runner := &SetPortRunner{
				Exec:    &RealExecRunner{},
				Env:     NewFileEnvManager(),
				Systemd: &RealSystemdRunner{},
				Out:     cmd.OutOrStdout(),
				ErrOut:  cmd.ErrOrStderr(),
			}
			return runner.Run(args[0])
		},
	}
}
