package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// RestoreRunner implements the restore command.
type RestoreRunner struct {
	Exec      ExecRunner
	Env       EnvManager
	FS        FileSystem
	Out       io.Writer
	ErrOut    io.Writer
	CheckRoot func() error
}

// NewRestoreCmd creates the "restore" command.
func NewRestoreCmd(runner *RestoreRunner) *cobra.Command {
	if runner == nil {
		runner = &RestoreRunner{
			Exec:      &RealExecRunner{},
			Env:       NewFileEnvManager(),
			FS:        &RealFileSystem{},
			CheckRoot: requireRoot,
		}
	}
	return &cobra.Command{
		Use:   "restore <archive.tar.gz>",
		Short: "Restore database and configuration from a backup archive",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if runner.Out == nil {
				runner.Out = cmd.OutOrStdout()
			}
			if runner.ErrOut == nil {
				runner.ErrOut = cmd.ErrOrStderr()
			}
			return runner.Run(args[0])
		},
	}
}

// Run performs the restore from a .tar.gz archive.
func (r *RestoreRunner) Run(archive string) error {
	if r.CheckRoot != nil {
		if err := r.CheckRoot(); err != nil {
			return err
		}
	}
	if !r.FS.Exists(archive) {
		return fmt.Errorf("file not found: %s", archive)
	}

	tmpDir, err := r.FS.TempDir("heimdall-restore-")
	if err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer r.FS.RemoveAll(tmpDir)

	// Extract archive
	_, exitCode, err := r.Exec.Run("tar", "xzf", archive, "-C", tmpDir)
	if err != nil || exitCode != 0 {
		return fmt.Errorf("failed to extract archive")
	}

	// Determine restore directory: check if backend.env is directly in tmpDir,
	// otherwise look for a single subdirectory (standard tar extraction pattern).
	restoreDir := tmpDir
	envBackup := filepath.Join(tmpDir, "backend.env")
	if !r.FS.Exists(envBackup) {
		// Try to find a subdirectory created by tar extraction
		entries, err := os.ReadDir(tmpDir)
		if err == nil && len(entries) == 1 && entries[0].IsDir() {
			restoreDir = filepath.Join(tmpDir, entries[0].Name())
		}
	}

	// Restore config
	envBackup = filepath.Join(restoreDir, "backend.env")
	envDest := r.Env.GetEnvFilePath()
	if r.FS.Exists(envBackup) {
		if err := r.FS.CopyFile(envBackup, envDest); err != nil {
			fmt.Fprintf(r.ErrOut, "Config:   restore failed: %v\n", err)
		} else {
			// Set permissions and ownership
			_ = os.Chmod(envDest, 0640)
			r.Exec.Run("chown", "root:heimdall", envDest)
			fmt.Fprintln(r.Out, "Config:   restored")
		}
	}

	// Restore database
	sqlBackup := filepath.Join(restoreDir, "database.sql")
	if r.FS.Exists(sqlBackup) {
		// Re-read env from restored config
		env, err := r.Env.ReadEnv()
		if err != nil {
			fmt.Fprintf(r.ErrOut, "Database: could not read restored config: %v\n", err)
		} else {
			dbHost := envDefault(env, "DATABASE_HOST", "localhost")
			dbPort := envDefault(env, "DATABASE_PORT", "5432")
			dbName := envDefault(env, "DATABASE_NAME", "heimdall-server-production")
			dbUser := envDefault(env, "DATABASE_USERNAME", "postgres")
			dbPass := env["DATABASE_PASSWORD"]

			if dbPass != "" {
				pgEnv := map[string]string{"PGPASSWORD": dbPass}
				_, exitCode, err := r.Exec.RunWithEnv(pgEnv, "psql",
					"-h", dbHost, "-p", dbPort, "-U", dbUser, "-d", dbName, "-f", sqlBackup)
				if err != nil || exitCode != 0 {
					fmt.Fprintln(r.ErrOut, "Database: restore FAILED")
				} else {
					fmt.Fprintln(r.Out, "Database: restored")
				}
			} else {
				fmt.Fprintln(r.Out, "Database: skipped (no password in restored config)")
			}
		}
	}

	fmt.Fprintln(r.Out)
	fmt.Fprintf(r.Out, "Restart the service: sudo systemctl restart %s\n", ServiceName)
	return nil
}
