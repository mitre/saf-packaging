package cmd

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newServiceRunner() (*ServiceRunner, *FakeSystemdRunner, *FakeExecRunner, *bytes.Buffer) {
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	systemd := &FakeSystemdRunner{
		ActiveServices: map[string]bool{ServiceName: true},
		Properties:     map[string]string{},
	}
	exec := &FakeExecRunner{Results: map[string]FakeExecResult{}}
	env := &FakeEnvManager{Env: map[string]string{}}
	return &ServiceRunner{
		Systemd: systemd,
		Exec:    exec,
		Env:     env,
		Out:     out,
		ErrOut:  errOut,
	}, systemd, exec, out
}

func TestServiceStart(t *testing.T) {
	runner, systemd, _, out := newServiceRunner()
	err := runner.Start()
	require.NoError(t, err)
	assert.Contains(t, out.String(), "Service started.")
	assert.Contains(t, systemd.Actions, "start:"+ServiceName)
}

func TestServiceStop(t *testing.T) {
	runner, systemd, _, out := newServiceRunner()
	err := runner.Stop()
	require.NoError(t, err)
	assert.Contains(t, out.String(), "Service stopped.")
	assert.Contains(t, systemd.Actions, "stop:"+ServiceName)
}

func TestServiceRestart(t *testing.T) {
	runner, systemd, _, out := newServiceRunner()
	err := runner.Restart()
	require.NoError(t, err)
	assert.Contains(t, out.String(), "Service restarted.")
	assert.Contains(t, systemd.Actions, "restart:"+ServiceName)
}

func TestServiceLogs_NoFollow(t *testing.T) {
	runner, _, exec, out := newServiceRunner()
	exec.Results["journalctl -u"] = FakeExecResult{Stdout: "log line 1\nlog line 2", ExitCode: 0}

	err := runner.Logs(50, false)
	require.NoError(t, err)
	assert.Contains(t, out.String(), "log line 1")
}

func TestServiceDiag(t *testing.T) {
	runner, _, exec, out := newServiceRunner()
	exec.Results["cat /etc/os-release"] = FakeExecResult{Stdout: "NAME=TestOS\nVERSION=1.0\n", ExitCode: 0}
	exec.Results["uname -rm"] = FakeExecResult{Stdout: "5.14.0 x86_64", ExitCode: 0}
	exec.Results["free -h"] = FakeExecResult{Stdout: "              total\nMem:          16Gi", ExitCode: 0}
	exec.Results["ss -tlnp"] = FakeExecResult{Stdout: "LISTEN 0 128 *:3000\nLISTEN 0 128 *:5432", ExitCode: 0}

	err := runner.Diag()
	require.NoError(t, err)
	assert.Contains(t, out.String(), "Diagnostic Report")
	assert.Contains(t, out.String(), "--- OS ---")
	assert.Contains(t, out.String(), "Kernel: 5.14.0 x86_64")
	assert.Contains(t, out.String(), "--- Memory ---")
	assert.Contains(t, out.String(), ":3000")
}
