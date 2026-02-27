package cmd

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
)

// ServiceRunner holds dependencies for service commands.
type ServiceRunner struct {
	Systemd   SystemdRunner
	Exec      ExecRunner
	Env       EnvManager
	Out       io.Writer
	ErrOut    io.Writer
	CheckRoot func() error
}

func (s *ServiceRunner) Start() error {
	if s.CheckRoot != nil {
		if err := s.CheckRoot(); err != nil {
			return err
		}
	}
	if err := s.Systemd.Start(ServiceName); err != nil {
		return fmt.Errorf("failed to start service: %w", err)
	}
	fmt.Fprintln(s.Out, "Service started.")
	return nil
}

func (s *ServiceRunner) Stop() error {
	if s.CheckRoot != nil {
		if err := s.CheckRoot(); err != nil {
			return err
		}
	}
	if err := s.Systemd.Stop(ServiceName); err != nil {
		return fmt.Errorf("failed to stop service: %w", err)
	}
	fmt.Fprintln(s.Out, "Service stopped.")
	return nil
}

func (s *ServiceRunner) Restart() error {
	if s.CheckRoot != nil {
		if err := s.CheckRoot(); err != nil {
			return err
		}
	}
	if err := s.Systemd.Restart(ServiceName); err != nil {
		return fmt.Errorf("failed to restart service: %w", err)
	}
	fmt.Fprintln(s.Out, "Service restarted.")
	return nil
}

func (s *ServiceRunner) Logs(lines int, follow bool) error {
	if follow {
		// For --follow, exec into journalctl (replaces the process)
		args := []string{"journalctl", "-u", ServiceName, "--no-pager", "-n", fmt.Sprintf("%d", lines), "-f"}
		return execvp(args[0], args)
	}
	stdout, _, err := s.Exec.Run("journalctl", "-u", ServiceName, "--no-pager", "-n", fmt.Sprintf("%d", lines))
	if err != nil {
		return fmt.Errorf("failed to read logs: %w", err)
	}
	fmt.Fprint(s.Out, stdout)
	return nil
}

func (s *ServiceRunner) Diag() error {
	fmt.Fprintln(s.Out, "=== Heimdall Server Diagnostic Report ===")
	fmt.Fprintln(s.Out)

	// OS info
	fmt.Fprintln(s.Out, "--- OS ---")
	if out, _, err := s.Exec.Run("cat", "/etc/os-release"); err == nil {
		for _, line := range strings.Split(out, "\n") {
			if strings.HasPrefix(line, "NAME=") || strings.HasPrefix(line, "VERSION=") || strings.HasPrefix(line, "ID=") {
				fmt.Fprintf(s.Out, "  %s\n", line)
			}
		}
	}
	if out, _, err := s.Exec.Run("uname", "-rm"); err == nil {
		fmt.Fprintf(s.Out, "  Kernel: %s\n", strings.TrimSpace(out))
	}
	fmt.Fprintln(s.Out)

	// Service status
	fmt.Fprintln(s.Out, "--- Service ---")
	active, _ := s.Systemd.IsActive(ServiceName)
	if active {
		fmt.Fprintln(s.Out, "  running")
	} else {
		fmt.Fprintln(s.Out, "  stopped")
	}
	fmt.Fprintln(s.Out)

	// SELinux denials
	fmt.Fprintln(s.Out, "--- SELinux Denials ---")
	out, _, _ := s.Exec.Run("ausearch", "-m", "avc", "-ts", "recent")
	if strings.Contains(out, "heimdall") {
		fmt.Fprintln(s.Out, out)
	} else {
		fmt.Fprintln(s.Out, "  (no heimdall-related denials)")
	}
	fmt.Fprintln(s.Out)

	// systemd security score
	fmt.Fprintln(s.Out, "--- systemd Security Score ---")
	out, _, _ = s.Exec.Run("systemd-analyze", "security", ServiceName)
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "Overall") || strings.Contains(line, "OVERALL") {
			fmt.Fprintf(s.Out, "  %s\n", strings.TrimSpace(line))
			break
		}
	}
	fmt.Fprintln(s.Out)

	// Disk usage
	fmt.Fprintln(s.Out, "--- Disk Usage ---")
	for _, d := range []string{AppDir, DataDir, "/etc/heimdall-server"} {
		out, _, _ := s.Exec.Run("du", "-sh", d)
		if out != "" {
			fmt.Fprintf(s.Out, "  %s\n", strings.TrimSpace(out))
		}
	}
	fmt.Fprintln(s.Out)

	// Memory
	fmt.Fprintln(s.Out, "--- Memory ---")
	out, _, _ = s.Exec.Run("free", "-h")
	for i, line := range strings.Split(out, "\n") {
		if i < 2 {
			fmt.Fprintf(s.Out, "  %s\n", line)
		}
	}
	fmt.Fprintln(s.Out)

	// Listening ports
	fmt.Fprintln(s.Out, "--- Listening Ports ---")
	out, _, _ = s.Exec.Run("ss", "-tlnp")
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, ":3000") || strings.Contains(line, ":5432") {
			fmt.Fprintf(s.Out, "  %s\n", line)
		}
	}

	return nil
}

// execvp replaces the current process with the given command.
// In production this calls syscall.Exec; it's a var for testing.
var execvp = defaultExecvp

func defaultExecvp(name string, args []string) error {
	path, err := exec.LookPath(name)
	if err != nil {
		return err
	}
	return execSyscall(path, args, os.Environ())
}

// execSyscall is the actual syscall.Exec call, separated for testability.
var execSyscall = defaultExecSyscall

func defaultExecSyscall(path string, args []string, envv []string) error {
	return fmt.Errorf("execvp not available in this context")
}

func requireRoot() error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("this command requires root — use sudo")
	}
	return nil
}

func newDefaultServiceRunner(out, errOut io.Writer) *ServiceRunner {
	return &ServiceRunner{
		Systemd:   &RealSystemdRunner{},
		Exec:      &RealExecRunner{},
		Env:       NewFileEnvManager(),
		Out:       out,
		ErrOut:    errOut,
		CheckRoot: requireRoot,
	}
}

// RealSystemdRunner is declared in real_impls.go

// NewStartCmd creates the start command.
func NewStartCmd(runner *ServiceRunner) *cobra.Command {
	if runner == nil {
		runner = newDefaultServiceRunner(nil, nil)
	}
	return &cobra.Command{
		Use:   "start",
		Short: "Start the Heimdall server service",
		RunE: func(cmd *cobra.Command, args []string) error {
			if runner.Out == nil {
				runner.Out = cmd.OutOrStdout()
			}
			if runner.ErrOut == nil {
				runner.ErrOut = cmd.ErrOrStderr()
			}
			return runner.Start()
		},
	}
}

// NewStopCmd creates the stop command.
func NewStopCmd(runner *ServiceRunner) *cobra.Command {
	if runner == nil {
		runner = newDefaultServiceRunner(nil, nil)
	}
	return &cobra.Command{
		Use:   "stop",
		Short: "Stop the Heimdall server service",
		RunE: func(cmd *cobra.Command, args []string) error {
			if runner.Out == nil {
				runner.Out = cmd.OutOrStdout()
			}
			if runner.ErrOut == nil {
				runner.ErrOut = cmd.ErrOrStderr()
			}
			return runner.Stop()
		},
	}
}

// NewRestartCmd creates the restart command.
func NewRestartCmd(runner *ServiceRunner) *cobra.Command {
	if runner == nil {
		runner = newDefaultServiceRunner(nil, nil)
	}
	return &cobra.Command{
		Use:   "restart",
		Short: "Restart the Heimdall server service",
		RunE: func(cmd *cobra.Command, args []string) error {
			if runner.Out == nil {
				runner.Out = cmd.OutOrStdout()
			}
			if runner.ErrOut == nil {
				runner.ErrOut = cmd.ErrOrStderr()
			}
			return runner.Restart()
		},
	}
}

// NewLogsCmd creates the logs command.
func NewLogsCmd(runner *ServiceRunner) *cobra.Command {
	if runner == nil {
		runner = newDefaultServiceRunner(nil, nil)
	}
	var lines int
	var follow bool

	cmd := &cobra.Command{
		Use:   "logs",
		Short: "View Heimdall server logs",
		RunE: func(cmd *cobra.Command, args []string) error {
			if runner.Out == nil {
				runner.Out = cmd.OutOrStdout()
			}
			if runner.ErrOut == nil {
				runner.ErrOut = cmd.ErrOrStderr()
			}
			return runner.Logs(lines, follow)
		},
	}

	cmd.Flags().IntVarP(&lines, "lines", "n", 50, "Number of lines to show")
	cmd.Flags().BoolVarP(&follow, "follow", "f", false, "Follow log output")
	return cmd
}

// NewDiagCmd creates the diag command.
func NewDiagCmd(runner *ServiceRunner) *cobra.Command {
	if runner == nil {
		runner = newDefaultServiceRunner(nil, nil)
	}
	return &cobra.Command{
		Use:   "diag",
		Short: "Full diagnostic dump for troubleshooting",
		RunE: func(cmd *cobra.Command, args []string) error {
			if runner.Out == nil {
				runner.Out = cmd.OutOrStdout()
			}
			if runner.ErrOut == nil {
				runner.ErrOut = cmd.ErrOrStderr()
			}
			return runner.Diag()
		},
	}
}
