package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
)

// StatusRunner displays system status using injected dependencies.
type StatusRunner struct {
	Exec    ExecRunner
	Systemd SystemdRunner
	Env     EnvManager
	FS      FileSystem
	DB      DBConnector
	Out     io.Writer
}

// NewStatusCmd creates the status cobra command.
func NewStatusCmd(runner *StatusRunner) *cobra.Command {
	if runner == nil {
		runner = &StatusRunner{
			Exec:    &RealExecRunner{},
			Systemd: &RealSystemdRunner{},
			Env:     NewFileEnvManager(),
			FS:      &RealFileSystem{},
			DB:      &RealDBConnector{},
		}
	}

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show Heimdall Server status",
		Long:  `Shows service state, database connectivity, SELinux, fapolicyd, firewalld, and config.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if runner.Out == nil {
				runner.Out = cmd.OutOrStdout()
			}
			return runner.Run()
		},
	}

	return cmd
}

// Run displays the full status report.
func (s *StatusRunner) Run() error {
	env, err := s.Env.ReadEnv()
	if err != nil {
		return fmt.Errorf("reading env: %w", err)
	}

	port := envDefault(env, "PORT", "3000")

	// Version
	versionData, err := s.FS.ReadFile(AppDir + "/apps/backend/package.json")
	version := "(unknown)"
	if err == nil {
		// Simple extraction - avoid json dependency for a single field
		if idx := strings.Index(string(versionData), `"version"`); idx >= 0 {
			rest := string(versionData[idx:])
			if q1 := strings.Index(rest, `:"`); q1 >= 0 {
				rest = rest[q1+2:]
				if q2 := strings.Index(rest, `"`); q2 >= 0 {
					version = rest[:q2]
				}
			}
		}
	}
	fmt.Fprintf(s.Out, "Heimdall Server v%s\n", version)

	// Service
	fmt.Fprintln(s.Out)
	fmt.Fprintln(s.Out, "Service")
	active, _ := s.Systemd.IsActive(ServiceName)
	if active {
		pid, _ := s.Systemd.ShowProperty(ServiceName, "MainPID")
		since, _ := s.Systemd.ShowProperty(ServiceName, "ActiveEnterTimestamp")
		extra := ""
		if pid != "" {
			extra += "  pid=" + pid
		}
		if since != "" {
			extra += "  since " + since
		}
		fmt.Fprintf(s.Out, "  %s\n", Ok("running"+extra))
	} else {
		fmt.Fprintf(s.Out, "  %s\n", Warn("stopped"))
	}
	fmt.Fprintf(s.Out, "  Port: %s\n", port)

	// Database
	fmt.Fprintln(s.Out)
	fmt.Fprintln(s.Out, "Database")
	dbHost := envDefault(env, "DATABASE_HOST", "localhost")
	dbPort := envDefault(env, "DATABASE_PORT", "5432")
	dbName := envDefault(env, "DATABASE_NAME", "heimdall-server-production")
	dbUser := envDefault(env, "DATABASE_USERNAME", "postgres")
	dbPass := env["DATABASE_PASSWORD"]
	fmt.Fprintf(s.Out, "  Target: %s@%s:%s/%s\n", dbUser, dbHost, dbPort, dbName)

	// Local PG service check
	if isLocalHost(dbHost) {
		pgFound := false
		for ver := 18; ver >= 13; ver-- {
			svc := fmt.Sprintf("postgresql-%d", ver)
			if a, _ := s.Systemd.IsActive(svc); a {
				fmt.Fprintf(s.Out, "  %s\n", Ok(svc+" running"))
				pgFound = true
				break
			}
		}
		if !pgFound {
			if a, _ := s.Systemd.IsActive("postgresql"); a {
				fmt.Fprintf(s.Out, "  %s\n", Ok("postgresql running"))
			} else {
				fmt.Fprintf(s.Out, "  %s\n", Fail("no local PostgreSQL service running"))
			}
		}
	} else {
		fmt.Fprintf(s.Out, "  %s\n", Skip(fmt.Sprintf("remote database (%s:%s)", dbHost, dbPort)))
	}

	// DB connectivity
	if dbPass != "" {
		dbPortInt := 5432
		fmt.Sscanf(dbPort, "%d", &dbPortInt)
		tables, err := s.DB.TableCount(dbHost, dbPortInt, dbUser, dbPass, dbName)
		if err == nil {
			fmt.Fprintf(s.Out, "  %s\n", Ok(fmt.Sprintf("connected (%d tables)", tables)))
		} else {
			fmt.Fprintf(s.Out, "  %s\n", Fail("connection failed"))
		}
	} else {
		fmt.Fprintf(s.Out, "  %s\n", Warn("DATABASE_PASSWORD not set"))
	}

	// SELinux
	fmt.Fprintln(s.Out)
	fmt.Fprintln(s.Out, "SELinux")
	geOut, _, geErr := s.Exec.Run("getenforce")
	if geErr == nil && strings.TrimSpace(geOut) != "" {
		mode := strings.TrimSpace(geOut)
		switch mode {
		case "Enforcing":
			fmt.Fprintf(s.Out, "  %s\n", Ok("Enforcing"))
		case "Permissive":
			fmt.Fprintf(s.Out, "  %s\n", Warn("Permissive"))
		default:
			fmt.Fprintf(s.Out, "  %s\n", Skip("Disabled"))
		}

		// Policy module
		modOut, _, _ := s.Exec.Run("semodule", "-l")
		if strings.Contains(modOut, "heimdall_server") {
			fmt.Fprintf(s.Out, "  %s\n", Ok("heimdall_server policy module loaded"))
		} else {
			fmt.Fprintf(s.Out, "  %s\n", Fail("heimdall_server policy module NOT loaded"))
		}

		// Port registration
		portOut, _, _ := s.Exec.Run("semanage", "port", "-l")
		if strings.Contains(portOut, "heimdall_server_port_t") {
			fmt.Fprintf(s.Out, "  %s\n", Ok("port type: heimdall_server_port_t"))
		} else {
			fmt.Fprintf(s.Out, "  %s\n", Fail(fmt.Sprintf("port %s not registered with SELinux", port)))
		}
	} else {
		fmt.Fprintf(s.Out, "  %s\n", Skip("not available"))
	}

	// fapolicyd
	fmt.Fprintln(s.Out)
	fmt.Fprintln(s.Out, "fapolicyd")
	fapActive, _ := s.Systemd.IsActive("fapolicyd")
	if fapActive {
		fmt.Fprintf(s.Out, "  %s\n", Ok("running"))
		trustFile := "/etc/fapolicyd/trust.d/heimdall-server"
		data, err := s.FS.ReadFile(trustFile)
		if err == nil {
			count := 0
			for _, line := range strings.Split(string(data), "\n") {
				line = strings.TrimSpace(line)
				if line != "" && !strings.HasPrefix(line, "#") {
					count++
				}
			}
			fmt.Fprintf(s.Out, "  %s\n", Ok(fmt.Sprintf("%d trusted file(s)", count)))
		} else {
			fmt.Fprintf(s.Out, "  %s\n", Warn("no trust file"))
		}
	} else {
		fmt.Fprintf(s.Out, "  %s\n", Skip("not installed"))
	}

	// firewalld
	fmt.Fprintln(s.Out)
	fmt.Fprintln(s.Out, "firewalld")
	fwActive, _ := s.Systemd.IsActive("firewalld")
	if fwActive {
		fmt.Fprintf(s.Out, "  %s\n", Ok("running"))

		// Check service enabled
		_, exitCode, _ := s.Exec.Run("firewall-cmd", "--query-service="+ServiceName)
		if exitCode == 0 {
			fmt.Fprintf(s.Out, "  %s\n", Ok("heimdall-server service enabled"))
		} else {
			fmt.Fprintf(s.Out, "  %s\n", Warn("heimdall-server service not enabled"))
		}

		// Active zone
		zoneOut, exitCode, _ := s.Exec.Run("firewall-cmd", "--get-active-zones")
		if exitCode == 0 && zoneOut != "" {
			zone := strings.SplitN(strings.TrimSpace(zoneOut), "\n", 2)[0]
			fmt.Fprintf(s.Out, "  Zone: %s\n", zone)
		}
	} else {
		fmt.Fprintf(s.Out, "  %s\n", Skip("not installed"))
	}

	// Config
	fmt.Fprintln(s.Out)
	fmt.Fprintln(s.Out, "Config")
	fmt.Fprintf(s.Out, "  File: %s\n", s.Env.GetEnvFilePath())

	// Auth providers
	providers := []string{"Local"}
	if env["LOCAL_LOGIN_DISABLED"] == "true" {
		providers[0] = "Local (disabled)"
	}
	if env["OKTA_CLIENTID"] != "" {
		providers = append(providers, "Okta")
	}
	if env["GITHUB_CLIENTID"] != "" {
		providers = append(providers, "GitHub")
	}
	if env["GITLAB_CLIENTID"] != "" {
		providers = append(providers, "GitLab")
	}
	if env["GOOGLE_CLIENTID"] != "" {
		providers = append(providers, "Google")
	}
	if env["OIDC_CLIENTID"] != "" {
		name := env["OIDC_NAME"]
		if name == "" {
			name = "unnamed"
		}
		providers = append(providers, fmt.Sprintf("OIDC (%s)", name))
	}
	if strings.EqualFold(env["LDAP_ENABLED"], "true") {
		providers = append(providers, "LDAP")
	}
	fmt.Fprintf(s.Out, "  Auth: %s\n", strings.Join(providers, ", "))

	return nil
}
