package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
)

// ResetPasswordRunner holds dependencies for the reset-password command.
type ResetPasswordRunner struct {
	Exec      ExecRunner
	Env       EnvManager
	Hasher    PasswordHasher
	Out       io.Writer
	ErrOut    io.Writer
	CheckRoot func() error
}

// Run executes the reset-password logic.
func (r *ResetPasswordRunner) Run(email, password string) error {
	if r.CheckRoot != nil {
		if err := r.CheckRoot(); err != nil {
			return err
		}
	}
	env, err := r.Env.ReadEnv()
	if err != nil {
		return fmt.Errorf("failed to read env: %w", err)
	}

	dbHost := envDefault(env, "DATABASE_HOST", "localhost")
	dbPort := envDefault(env, "DATABASE_PORT", "5432")
	dbName := envDefault(env, "DATABASE_NAME", "heimdall-server-production")
	dbUser := envDefault(env, "DATABASE_USERNAME", "postgres")
	dbPass := env["DATABASE_PASSWORD"]

	if dbPass == "" {
		return fmt.Errorf("DATABASE_PASSWORD not set in %s", r.Env.GetEnvFilePath())
	}

	rules := DefaultPasswordRules()
	generated := false

	if password == "" {
		pw, err := GeneratePassword(rules)
		if err != nil {
			return fmt.Errorf("failed to generate password: %w", err)
		}
		password = pw
		generated = true
	} else {
		errs := ValidatePassword(password, rules)
		if len(errs) > 0 {
			fmt.Fprintln(r.ErrOut, "Password does not meet complexity requirements:")
			for _, e := range errs {
				fmt.Fprintf(r.ErrOut, "  - %s\n", e)
			}
			fmt.Fprintln(r.ErrOut)
			fmt.Fprintln(r.ErrOut, "Requirements: 15+ chars, all 4 character classes (lower, upper, digit, special),")
			fmt.Fprintln(r.ErrOut, "no 4+ consecutive chars from the same class.")
			return fmt.Errorf("password validation failed")
		}
	}

	fmt.Fprintln(r.Out, "Hashing password...")
	hashed, err := r.Hasher.Hash(password)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	safeHash := strings.ReplaceAll(hashed, "'", "''")
	safeEmail := strings.ReplaceAll(email, "'", "''")
	sql := fmt.Sprintf(
		`UPDATE "Users" SET "encryptedPassword" = '%s', "passwordChangedAt" = NOW(), "forcePasswordChange" = false, "updatedAt" = NOW() WHERE email = '%s';`,
		safeHash, safeEmail,
	)

	pgEnv := map[string]string{"PGPASSWORD": dbPass}
	stdout, _, err := r.Exec.RunWithEnv(pgEnv, "psql",
		"-h", dbHost, "-p", dbPort, "-U", dbUser,
		"-d", dbName, "-tAc", sql,
	)
	if err != nil {
		return fmt.Errorf("database update failed: %w", err)
	}

	if strings.Contains(stdout, "UPDATE 0") {
		return fmt.Errorf("no user found with email: %s", email)
	}

	fmt.Fprintln(r.Out)
	fmt.Fprintf(r.Out, "Password reset for %s\n", email)
	if generated {
		fmt.Fprintln(r.Out)
		fmt.Fprintf(r.Out, "  New password: %s\n", password)
		fmt.Fprintln(r.Out)
		fmt.Fprintln(r.Out, "  Save this password — it will not be shown again.")
	}

	return nil
}

// NewResetPasswordCmd creates the reset-password cobra command.
func NewResetPasswordCmd(runner *ResetPasswordRunner) *cobra.Command {
	if runner == nil {
		runner = &ResetPasswordRunner{
			Exec:      &RealExecRunner{},
			Env:       NewFileEnvManager(),
			Hasher:    &BcryptHasher{Cost: 14},
			CheckRoot: requireRoot,
		}
	}
	var password string

	cmd := &cobra.Command{
		Use:   "reset-password [email]",
		Short: "Reset a user's password",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if runner.Out == nil {
				runner.Out = cmd.OutOrStdout()
			}
			if runner.ErrOut == nil {
				runner.ErrOut = cmd.ErrOrStderr()
			}

			email := "admin@heimdall.local"
			if len(args) > 0 {
				email = args[0]
			}

			return runner.Run(email, password)
		},
	}

	cmd.Flags().StringVarP(&password, "password", "p", "", "New password (generated if omitted)")
	return cmd
}

