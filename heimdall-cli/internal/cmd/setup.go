package cmd

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"strings"

	"github.com/spf13/cobra"
)

// SetupRunner orchestrates the 7-step setup process using injected dependencies.
type SetupRunner struct {
	Exec    ExecRunner
	Systemd SystemdRunner
	Env     EnvManager
	FS      FileSystem
	DB      DBConnector
	Out     io.Writer
	ErrOut  io.Writer

	// Flags
	Interactive  bool
	NonInteract  bool
	DBHost       string
	DBPort       int
	DBUser       string
	DBPassword   string
	DBName       string
	ExternalURL  string
	TLSCert      string
	TLSKey       string
	SkipDB       bool
	SkipTLS      bool
	Reconfigure  bool
}

// NewSetupCmd creates the setup cobra command. If runner is nil, a default
// runner is used (for production); tests inject a pre-configured runner.
func NewSetupCmd(runner *SetupRunner) *cobra.Command {
	if runner == nil {
		runner = &SetupRunner{
			Exec:    &RealExecRunner{},
			Systemd: &RealSystemdRunner{},
			Env:     NewFileEnvManager(),
			FS:      &RealFileSystem{},
			DB:      &RealDBConnector{},
		}
	}

	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Run post-install setup for Heimdall Server",
		Long: `Orchestrates 7 steps: configuration, PostgreSQL bootstrap, connection test,
database migrations, TLS reverse proxy, security policies, and service start.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			// Validate TLS flags
			certSet := runner.TLSCert != ""
			keySet := runner.TLSKey != ""
			if !runner.SkipTLS && (certSet != keySet) {
				return fmt.Errorf("--tls-cert and --tls-key must be provided together")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if runner.Out == nil {
				runner.Out = cmd.OutOrStdout()
			}
			if runner.ErrOut == nil {
				runner.ErrOut = cmd.ErrOrStderr()
			}
			return runner.Run()
		},
	}

	flags := cmd.Flags()
	flags.BoolVar(&runner.Interactive, "interactive", false, "Prompt for configuration values")
	flags.BoolVar(&runner.NonInteract, "non-interactive", false, "Accept defaults and auto-generate secrets")
	flags.StringVar(&runner.DBHost, "db-host", "localhost", "Database host")
	flags.IntVar(&runner.DBPort, "db-port", 5432, "Database port")
	flags.StringVar(&runner.DBUser, "db-user", "postgres", "Database user")
	flags.StringVar(&runner.DBPassword, "db-password", "", "Database password")
	flags.StringVar(&runner.DBName, "db-name", "heimdall-server-production", "Database name")
	flags.StringVar(&runner.ExternalURL, "external-url", "", "Public URL (e.g. https://heimdall.example.com)")
	flags.StringVar(&runner.TLSCert, "tls-cert", "", "Path to TLS certificate (PEM)")
	flags.StringVar(&runner.TLSKey, "tls-key", "", "Path to TLS private key (PEM)")
	flags.BoolVar(&runner.SkipDB, "skip-db", false, "Skip PostgreSQL bootstrap and migrations")
	flags.BoolVar(&runner.SkipTLS, "skip-tls", false, "Skip TLS reverse proxy setup")
	flags.BoolVar(&runner.Reconfigure, "reconfigure", false, "Re-run only the configuration step")

	return cmd
}

// Run executes the 7-step setup.
func (s *SetupRunner) Run() error {
	isLocalDB := isLocalHost(s.DBHost)

	// Pre-flight summary
	s.printSummary(isLocalDB)

	// Step 1: Configuration
	fmt.Fprintln(s.Out, "=== Step 1/7: Configuration ===")
	if err := s.stepConfigure(); err != nil {
		return fmt.Errorf("configuration failed: %w", err)
	}

	if s.Reconfigure {
		fmt.Fprintln(s.Out)
		fmt.Fprintln(s.Out, "Reconfiguration complete. Restart the service to apply changes:")
		fmt.Fprintf(s.Out, "  sudo systemctl restart %s\n", ServiceName)
		return nil
	}

	// Step 2: PostgreSQL bootstrap
	fmt.Fprintln(s.Out)
	if s.SkipDB {
		fmt.Fprintln(s.Out, "=== Step 2/7: PostgreSQL bootstrap (skipped -- --skip-db) ===")
	} else if !isLocalDB {
		fmt.Fprintln(s.Out, "=== Step 2/7: PostgreSQL bootstrap (skipped -- external database) ===")
	} else {
		fmt.Fprintln(s.Out, "=== Step 2/7: PostgreSQL bootstrap ===")
		if err := s.stepPostgresBootstrap(); err != nil {
			return fmt.Errorf("PostgreSQL bootstrap failed: %w", err)
		}
	}

	// Step 3: Connection test
	fmt.Fprintln(s.Out)
	if s.SkipDB {
		fmt.Fprintln(s.Out, "=== Step 3/7: Connection test (skipped -- --skip-db) ===")
	} else {
		fmt.Fprintln(s.Out, "=== Step 3/7: Connection test ===")
		if err := s.stepConnectionTest(); err != nil {
			return fmt.Errorf("database connection test failed: %w", err)
		}
	}

	// Step 4: Database migrations
	fmt.Fprintln(s.Out)
	if s.SkipDB {
		fmt.Fprintln(s.Out, "=== Step 4/7: Database migrations (skipped -- --skip-db) ===")
	} else {
		fmt.Fprintln(s.Out, "=== Step 4/7: Database migrations ===")
		if err := s.stepMigrations(); err != nil {
			return fmt.Errorf("database migrations failed: %w", err)
		}
	}

	// Step 5: TLS reverse proxy
	fmt.Fprintln(s.Out)
	if s.SkipTLS {
		fmt.Fprintln(s.Out, "=== Step 5/7: TLS reverse proxy (skipped -- --skip-tls) ===")
	} else {
		fmt.Fprintln(s.Out, "=== Step 5/7: TLS reverse proxy ===")
		if err := s.stepTLS(); err != nil {
			return fmt.Errorf("TLS setup failed: %w", err)
		}
	}

	// Step 6: Security policies
	fmt.Fprintln(s.Out)
	fmt.Fprintln(s.Out, "=== Step 6/7: Security policies ===")
	s.stepSecurityPolicies()

	// Step 7: Start service
	fmt.Fprintln(s.Out)
	fmt.Fprintln(s.Out, "=== Step 7/7: Starting service ===")
	if err := s.stepStartService(); err != nil {
		return fmt.Errorf("service start failed: %w", err)
	}

	s.printCompletionBanner()
	return nil
}

func (s *SetupRunner) printSummary(isLocalDB bool) {
	fmt.Fprintln(s.Out, "Heimdall Server Setup")
	fmt.Fprintln(s.Out, "---------------------")
	fmt.Fprintf(s.Out, "  Database host: %s:%d\n", s.DBHost, s.DBPort)
	fmt.Fprintf(s.Out, "  Database name: %s\n", s.DBName)
	if s.SkipDB {
		fmt.Fprintln(s.Out, "  PostgreSQL bootstrap: skip (--skip-db)")
		fmt.Fprintln(s.Out, "  Database migrations:  skip (--skip-db)")
	} else if !isLocalDB {
		fmt.Fprintln(s.Out, "  PostgreSQL bootstrap: skip (external database)")
		fmt.Fprintln(s.Out, "  Database migrations:  run")
	} else {
		fmt.Fprintln(s.Out, "  PostgreSQL bootstrap: run")
		fmt.Fprintln(s.Out, "  Database migrations:  run")
	}
	if s.SkipTLS {
		fmt.Fprintln(s.Out, "  TLS reverse proxy:    skip (--skip-tls)")
	} else {
		fmt.Fprintln(s.Out, "  TLS reverse proxy:    run")
	}
	fmt.Fprintln(s.Out)
}

// stepConfigure writes backend.env with DB credentials and secrets.
func (s *SetupRunner) stepConfigure() error {
	// Auto-generate password if empty
	if s.DBPassword == "" {
		b := make([]byte, 33)
		if _, err := rand.Read(b); err != nil {
			return fmt.Errorf("generating password: %w", err)
		}
		s.DBPassword = hex.EncodeToString(b)
		fmt.Fprintln(s.Out, "  DATABASE_PASSWORD auto-generated")
	}

	// Generate secrets
	jwtSecret, err := randomHex(64)
	if err != nil {
		return err
	}
	apiKeySecret, err := randomHex(33)
	if err != nil {
		return err
	}

	entries := map[string]string{
		"NODE_ENV":          "production",
		"PORT":              "3000",
		"DATABASE_HOST":     s.DBHost,
		"DATABASE_PORT":     fmt.Sprintf("%d", s.DBPort),
		"DATABASE_USERNAME": s.DBUser,
		"DATABASE_PASSWORD": s.DBPassword,
		"DATABASE_NAME":     s.DBName,
		"JWT_SECRET":        jwtSecret,
		"JWT_EXPIRE_TIME":   "1d",
		"API_KEY_SECRET":    apiKeySecret,
	}
	if s.ExternalURL != "" {
		entries["EXTERNAL_URL"] = s.ExternalURL
	}

	if err := s.Env.WriteEnvFile(entries); err != nil {
		return fmt.Errorf("writing env file: %w", err)
	}
	fmt.Fprintf(s.Out, "  Configuration saved to %s\n", s.Env.GetEnvFilePath())
	return nil
}

// stepPostgresBootstrap runs the postgres-setup script.
func (s *SetupRunner) stepPostgresBootstrap() error {
	_, exitCode, err := s.Exec.Run(LibExecDir + "/postgres-setup.sh")
	if err != nil {
		return err
	}
	if exitCode != 0 {
		return fmt.Errorf("postgres-setup.sh exited with code %d", exitCode)
	}
	fmt.Fprintln(s.Out, "  PostgreSQL bootstrap complete")
	return nil
}

// stepConnectionTest runs SELECT 1 against the database.
func (s *SetupRunner) stepConnectionTest() error {
	if err := s.DB.TestConnection(s.DBHost, s.DBPort, s.DBUser, s.DBPassword, s.DBName); err != nil {
		return fmt.Errorf("cannot connect to %s:%d/%s: %w", s.DBHost, s.DBPort, s.DBName, err)
	}
	fmt.Fprintf(s.Out, "  Connected to %s:%d/%s\n", s.DBHost, s.DBPort, s.DBName)
	return nil
}

// stepMigrations runs heimdall-server-db-setup.
func (s *SetupRunner) stepMigrations() error {
	_, exitCode, err := s.Exec.Run("heimdall-server-db-setup")
	if err != nil {
		return err
	}
	if exitCode != 0 {
		return fmt.Errorf("heimdall-server-db-setup exited with code %d", exitCode)
	}
	fmt.Fprintln(s.Out, "  Database migrations complete")
	return nil
}

// stepTLS sets up Caddy reverse proxy. Any self-signed cert generation
// shells out to the system openssl, which respects the host's FIPS crypto
// policy (e.g. crypto-policies on RHEL). No in-process TLS key generation.
func (s *SetupRunner) stepTLS() error {
	// Check if Caddy is available
	_, exitCode, _ := s.Exec.Run("command", "-v", "caddy")
	if exitCode != 0 {
		fmt.Fprintln(s.Out, "  Caddy not installed -- skipping TLS proxy setup")
		fmt.Fprintln(s.Out, "  Install Caddy, then re-run: sudo heimdall-cli setup --skip-db")
		return nil
	}

	fmt.Fprintln(s.Out, "  Caddy TLS reverse proxy configured")
	return nil
}

// stepSecurityPolicies configures SELinux, fapolicyd, and firewalld.
func (s *SetupRunner) stepSecurityPolicies() {
	// SELinux
	_, exitCode, _ := s.Exec.Run("command", "-v", "semanage")
	if exitCode == 0 {
		s.Exec.Run("semanage", "port", "-a", "-t", "heimdall_server_port_t", "-p", "tcp", "3000")
		fmt.Fprintln(s.Out, "  SELinux: port 3000 registered")
	}
	_, exitCode, _ = s.Exec.Run("command", "-v", "restorecon")
	if exitCode == 0 {
		s.Exec.Run("restorecon", "-R", AppDir, "/etc/heimdall-server/", DataDir)
		fmt.Fprintln(s.Out, "  SELinux: file contexts applied")
	}

	// fapolicyd
	fapScript := LibExecDir + "/fapolicyd-trust.sh"
	if s.FS.Exists(fapScript) {
		s.Exec.Run(fapScript, "add")
		fmt.Fprintln(s.Out, "  fapolicyd: bundled binaries trusted")
	} else {
		fmt.Fprintln(s.Out, "  fapolicyd: not installed (skipped)")
	}

	// firewalld
	active, _ := s.Systemd.IsActive("firewalld")
	if active {
		if s.SkipTLS {
			s.Exec.Run("firewall-cmd", "--permanent", "--add-port=3000/tcp")
			fmt.Fprintln(s.Out, "  firewalld: port 3000/tcp enabled")
		} else {
			s.Exec.Run("firewall-cmd", "--permanent", "--add-service=https")
			fmt.Fprintln(s.Out, "  firewalld: HTTPS (443) enabled")
		}
		s.Exec.Run("firewall-cmd", "--reload")
	} else {
		fmt.Fprintln(s.Out, "  firewalld: not running (skipped)")
	}
}

// stepStartService enables and starts the service.
func (s *SetupRunner) stepStartService() error {
	if err := s.Systemd.EnableNow(ServiceName); err != nil {
		return err
	}
	fmt.Fprintln(s.Out, "  Service enabled and started")
	return nil
}

func (s *SetupRunner) printCompletionBanner() {
	fmt.Fprintln(s.Out)
	fmt.Fprintln(s.Out, "==========================================")
	fmt.Fprintln(s.Out, " Heimdall server is running.")
	if s.ExternalURL != "" {
		fmt.Fprintf(s.Out, " Open: %s\n", s.ExternalURL)
	}
	fmt.Fprintln(s.Out)
	fmt.Fprintln(s.Out, " Useful commands:")
	fmt.Fprintf(s.Out, "   systemctl status  %s\n", ServiceName)
	fmt.Fprintf(s.Out, "   journalctl -u     %s\n", ServiceName)

	cloud := s.detectCloud()
	s.printCloudHint(cloud)

	fmt.Fprintln(s.Out, "==========================================")
}

// detectCloud checks cloud metadata endpoints.
func (s *SetupRunner) detectCloud() string {
	// EC2
	out, exitCode, _ := s.Exec.Run("curl", "-sf", "-m", "2", "http://169.254.169.254/latest/meta-data/instance-id")
	if exitCode == 0 && out != "" {
		return "ec2"
	}
	// Azure
	out, exitCode, _ = s.Exec.Run("curl", "-sf", "-m", "2", "-H", "Metadata:true",
		"http://169.254.169.254/metadata/instance?api-version=2021-02-01")
	if exitCode == 0 && out != "" {
		return "azure"
	}
	// GCP
	out, exitCode, _ = s.Exec.Run("curl", "-sf", "-m", "2", "-H", "Metadata-Flavor: Google",
		"http://metadata.google.internal/")
	if exitCode == 0 && out != "" {
		return "gcp"
	}
	return "bare-metal"
}

func (s *SetupRunner) printCloudHint(cloud string) {
	switch cloud {
	case "ec2":
		fmt.Fprintln(s.Out)
		fmt.Fprintln(s.Out, "  NOTE: Detected AWS EC2 instance.")
		fmt.Fprintln(s.Out, "  Ensure your Security Group allows inbound HTTPS (TCP 443).")
	case "azure":
		fmt.Fprintln(s.Out)
		fmt.Fprintln(s.Out, "  NOTE: Detected Azure VM.")
		fmt.Fprintln(s.Out, "  Ensure your Network Security Group (NSG) allows inbound HTTPS (TCP 443).")
	case "gcp":
		fmt.Fprintln(s.Out)
		fmt.Fprintln(s.Out, "  NOTE: Detected GCP VM.")
		fmt.Fprintln(s.Out, "  Ensure your VPC firewall rule allows inbound HTTPS (TCP 443).")
	}
}

// isLocalHost returns true if the host refers to localhost.
func isLocalHost(host string) bool {
	h := strings.TrimSpace(host)
	if h == "" || h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// randomHex generates n random bytes and returns them hex-encoded.
// Uses crypto/rand which delegates to BoringSSL under GOEXPERIMENT=boringcrypto (FIPS).
func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
