package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
)

// BackupRunner implements the backup command.
type BackupRunner struct {
	Exec   ExecRunner
	Env    EnvManager
	FS     FileSystem
	Out    io.Writer
	ErrOut io.Writer
}

// NewBackupCmd creates the "backup" command.
func NewBackupCmd() *cobra.Command {
	var outputDir string

	cmd := &cobra.Command{
		Use:   "backup",
		Short: "Backup database and configuration to a timestamped archive",
		RunE: func(cmd *cobra.Command, args []string) error {
			if os.Geteuid() != 0 {
				return fmt.Errorf("this command must be run as root")
			}
			r := &BackupRunner{
				Exec:   &RealExecRunner{},
				Env:    NewFileEnvManager(),
				FS:     &RealFileSystem{},
				Out:    cmd.OutOrStdout(),
				ErrOut: cmd.ErrOrStderr(),
			}
			return r.Run(outputDir)
		},
	}

	cmd.Flags().StringVarP(&outputDir, "output", "o", ".", "Output directory for backup archive")
	return cmd
}

// Run performs the backup.
func (r *BackupRunner) Run(outputDir string) error {
	env, err := r.Env.ReadEnv()
	if err != nil {
		return fmt.Errorf("failed to read env: %w", err)
	}

	dbHost := envDefault(env, "DATABASE_HOST", "localhost")
	dbPort := envDefault(env, "DATABASE_PORT", "5432")
	dbName := envDefault(env, "DATABASE_NAME", "heimdall-server-production")
	dbUser := envDefault(env, "DATABASE_USERNAME", "postgres")
	dbPass := env["DATABASE_PASSWORD"]

	ts := time.Now().Format("20060102-150405")
	backupName := "heimdall-backup-" + ts
	backupDir := filepath.Join(outputDir, backupName)

	if err := r.FS.MkdirAll(backupDir, 0755); err != nil {
		return fmt.Errorf("failed to create backup directory: %w", err)
	}

	// Copy backend.env
	envPath := r.Env.GetEnvFilePath()
	if r.FS.Exists(envPath) {
		if err := r.FS.CopyFile(envPath, filepath.Join(backupDir, "backend.env")); err != nil {
			fmt.Fprintf(r.ErrOut, "Config:   copy failed: %v\n", err)
		} else {
			fmt.Fprintln(r.Out, "Config:   backed up")
		}
	}

	// Database backup
	if dbPass != "" {
		dumpFile := filepath.Join(backupDir, "database.sql")
		pgEnv := map[string]string{"PGPASSWORD": dbPass}
		_, exitCode, err := r.Exec.RunWithEnv(pgEnv, "pg_dump",
			"-h", dbHost, "-p", dbPort, "-U", dbUser, dbName, "-f", dumpFile)
		if err != nil || exitCode != 0 {
			fmt.Fprintln(r.ErrOut, "Database: backup FAILED")
		} else {
			fmt.Fprintln(r.Out, "Database: backed up")
		}
	} else {
		fmt.Fprintln(r.Out, "Database: skipped (no password configured)")
	}

	// Create tar.gz archive
	archive := backupDir + ".tar.gz"
	_, exitCode, err := r.Exec.Run("tar", "czf", archive, "-C", outputDir, backupName)
	if err != nil || exitCode != 0 {
		fmt.Fprintf(r.ErrOut, "Archive creation failed. Files in: %s\n", backupDir)
		return fmt.Errorf("failed to create archive")
	}

	// Clean up temp directory
	_ = r.FS.RemoveAll(backupDir)

	fmt.Fprintln(r.Out)
	fmt.Fprintf(r.Out, "Backup saved to: %s\n", archive)
	return nil
}
