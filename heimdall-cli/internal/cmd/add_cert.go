package cmd

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/spf13/cobra"
)

// AddCertRunner holds dependencies for the add-cert command.
type AddCertRunner struct {
	Exec      ExecRunner
	Env       EnvManager
	FS        FileSystem
	Out       io.Writer
	CheckRoot func() error
}

// Run executes the add-cert logic.
func (r *AddCertRunner) Run(certPath string) error {
	if r.CheckRoot != nil {
		if err := r.CheckRoot(); err != nil {
			return err
		}
	}
	if !r.FS.Exists(certPath) {
		return fmt.Errorf("file not found: %s", certPath)
	}

	basename := filepath.Base(certPath)
	dest := filepath.Join("/etc/pki/ca-trust/source/anchors", basename)

	if err := r.FS.CopyFile(certPath, dest); err != nil {
		return fmt.Errorf("failed to copy certificate: %w", err)
	}
	fmt.Fprintf(r.Out, "Copied %s to %s\n", basename, dest)

	_, _, err := r.Exec.Run("update-ca-trust")
	if err != nil {
		fmt.Fprintf(r.Out, "Warning: update-ca-trust failed.\n")
	} else {
		fmt.Fprintln(r.Out, "System trust store updated.")
	}

	caBundle := "/etc/pki/tls/certs/ca-bundle.crt"
	env, _ := r.Env.ReadEnv()
	if env["NODE_EXTRA_CA_CERTS"] != caBundle {
		if err := r.Env.WriteEnvKey("NODE_EXTRA_CA_CERTS", caBundle); err != nil {
			return fmt.Errorf("failed to update env: %w", err)
		}
		fmt.Fprintf(r.Out, "Set NODE_EXTRA_CA_CERTS=%s in backend.env\n", caBundle)
	}

	fmt.Fprintln(r.Out)
	fmt.Fprintln(r.Out, "Restart the service to pick up the new certificate:")
	fmt.Fprintf(r.Out, "  sudo systemctl restart %s\n", ServiceName)

	return nil
}

// NewAddCertCmd creates the add-cert command.
func NewAddCertCmd(runner *AddCertRunner) *cobra.Command {
	if runner == nil {
		runner = &AddCertRunner{
			Exec:      &RealExecRunner{},
			Env:       NewFileEnvManager(),
			FS:        &RealFileSystem{},
			CheckRoot: requireRoot,
		}
	}
	return &cobra.Command{
		Use:   "add-cert <cert-path>",
		Short: "Add an organizational CA certificate to the system trust store",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if runner.Out == nil {
				runner.Out = cmd.OutOrStdout()
			}
			return runner.Run(args[0])
		},
	}
}

// RealFileSystem is declared in backup.go
