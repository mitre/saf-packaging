package cmd

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestStatusRunner() (*StatusRunner, *bytes.Buffer) {
	out := new(bytes.Buffer)
	r := &StatusRunner{
		Exec: &FakeExecRunner{
			Results: make(map[string]FakeExecResult),
		},
		Systemd: &FakeSystemdRunner{
			ActiveServices: make(map[string]bool),
			Properties:     make(map[string]string),
		},
		Env: &FakeEnvManager{
			Env: map[string]string{
				"DATABASE_HOST":     "localhost",
				"DATABASE_PORT":     "5432",
				"DATABASE_USERNAME": "postgres",
				"DATABASE_PASSWORD": "secret",
				"DATABASE_NAME":     "heimdall-server-production",
				"PORT":              "3000",
			},
		},
		FS: NewFakeFileSystem(),
		DB: &FakeDBConnector{},
		Out: out,
	}
	return r, out
}

func TestStatusCmd_Help(t *testing.T) {
	cmd := NewStatusCmd(nil)
	out := new(bytes.Buffer)
	cmd.SetOut(out)
	cmd.SetArgs([]string{"--help"})
	err := cmd.Execute()
	require.NoError(t, err)
	assert.Contains(t, out.String(), "status")
}

func TestStatusRunner_ServiceActive(t *testing.T) {
	r, out := newTestStatusRunner()
	r.Systemd.(*FakeSystemdRunner).ActiveServices[ServiceName] = true
	r.Systemd.(*FakeSystemdRunner).Properties[ServiceName+":MainPID"] = "1234"
	r.Systemd.(*FakeSystemdRunner).Properties[ServiceName+":ActiveEnterTimestamp"] = "Mon 2026-01-01 00:00:00 UTC"
	r.DB.(*FakeDBConnector).Tables = 15

	err := r.Run()
	require.NoError(t, err)
	output := out.String()
	assert.Contains(t, output, "running")
	assert.Contains(t, output, "1234")
}

func TestStatusRunner_ServiceInactive(t *testing.T) {
	r, out := newTestStatusRunner()
	r.Systemd.(*FakeSystemdRunner).ActiveServices[ServiceName] = false

	err := r.Run()
	require.NoError(t, err)
	output := out.String()
	assert.Contains(t, output, "stopped")
}

func TestStatusRunner_DBConnectionSuccess(t *testing.T) {
	r, out := newTestStatusRunner()
	r.DB.(*FakeDBConnector).Tables = 42

	err := r.Run()
	require.NoError(t, err)
	output := out.String()
	assert.Contains(t, output, "42 tables")
}

func TestStatusRunner_DBConnectionFailure(t *testing.T) {
	r, out := newTestStatusRunner()
	r.DB.(*FakeDBConnector).TableErr = errors.New("connection refused")

	err := r.Run()
	require.NoError(t, err)
	output := out.String()
	assert.Contains(t, output, "connection failed")
}

func TestStatusRunner_SELinuxEnforcing(t *testing.T) {
	r, out := newTestStatusRunner()
	r.Exec.(*FakeExecRunner).Results["getenforce"] = FakeExecResult{Stdout: "Enforcing"}
	r.Exec.(*FakeExecRunner).Results["semodule -l"] = FakeExecResult{Stdout: "heimdall_server"}
	r.Exec.(*FakeExecRunner).Results["semanage port"] = FakeExecResult{Stdout: "heimdall_server_port_t"}

	err := r.Run()
	require.NoError(t, err)
	output := out.String()
	assert.Contains(t, output, "Enforcing")
}

func TestStatusRunner_SecretsMasked(t *testing.T) {
	r, out := newTestStatusRunner()
	r.Env.(*FakeEnvManager).Env["DATABASE_PASSWORD"] = "supersecretpassword123"

	err := r.Run()
	require.NoError(t, err)
	output := out.String()
	// The raw password should NOT appear in output
	assert.NotContains(t, output, "supersecretpassword123")
}

func TestStatusRunner_AuthProviders(t *testing.T) {
	r, out := newTestStatusRunner()
	r.Env.(*FakeEnvManager).Env["OKTA_CLIENTID"] = "abc123"
	r.Env.(*FakeEnvManager).Env["GITHUB_CLIENTID"] = "gh123"

	err := r.Run()
	require.NoError(t, err)
	output := out.String()
	assert.Contains(t, output, "Local")
	assert.Contains(t, output, "Okta")
	assert.Contains(t, output, "GitHub")
}
