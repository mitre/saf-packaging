package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// RealExecRunner implements ExecRunner using os/exec.
type RealExecRunner struct{}

func (r *RealExecRunner) Run(name string, args ...string) (string, int, error) {
	return r.RunWithEnv(nil, name, args...)
}

func (r *RealExecRunner) RunWithEnv(env map[string]string, name string, args ...string) (string, int, error) {
	c := exec.Command(name, args...)
	if env != nil {
		c.Env = os.Environ()
		for k, v := range env {
			c.Env = append(c.Env, k+"="+v)
		}
	}
	out, err := c.CombinedOutput()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return string(out), exitErr.ExitCode(), nil
		}
		return string(out), 1, err
	}
	return string(out), 0, nil
}

// RealSystemdRunner implements SystemdRunner using systemctl.
type RealSystemdRunner struct{}

func (r *RealSystemdRunner) IsActive(service string) (bool, error) {
	c := exec.Command("systemctl", "is-active", service)
	out, err := c.Output()
	return strings.TrimSpace(string(out)) == "active", err
}
func (r *RealSystemdRunner) Start(service string) error {
	return exec.Command("systemctl", "start", service).Run()
}
func (r *RealSystemdRunner) Stop(service string) error {
	return exec.Command("systemctl", "stop", service).Run()
}
func (r *RealSystemdRunner) Restart(service string) error {
	return exec.Command("systemctl", "restart", service).Run()
}
func (r *RealSystemdRunner) Enable(service string) error {
	return exec.Command("systemctl", "enable", service).Run()
}
func (r *RealSystemdRunner) EnableNow(service string) error {
	return exec.Command("systemctl", "enable", "--now", service).Run()
}
func (r *RealSystemdRunner) Reload(service string) error {
	return exec.Command("systemctl", "reload", service).Run()
}
func (r *RealSystemdRunner) ShowProperty(service, property string) (string, error) {
	c := exec.Command("systemctl", "show", "-p", property, "--value", service)
	out, err := c.Output()
	return strings.TrimSpace(string(out)), err
}

// RealFileSystem implements FileSystem using real OS operations.
type RealFileSystem struct{}

func (r *RealFileSystem) ReadFile(path string) ([]byte, error)  { return os.ReadFile(path) }
func (r *RealFileSystem) WriteFile(path string, data []byte, perm os.FileMode) error {
	return os.WriteFile(path, data, perm)
}
func (r *RealFileSystem) Stat(path string) (os.FileInfo, error) { return os.Stat(path) }
func (r *RealFileSystem) CopyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0644)
}
func (r *RealFileSystem) MkdirAll(path string, perm os.FileMode) error {
	return os.MkdirAll(path, perm)
}
func (r *RealFileSystem) TempDir(prefix string) (string, error) {
	return os.MkdirTemp("", prefix)
}
func (r *RealFileSystem) RemoveAll(path string) error { return os.RemoveAll(path) }
func (r *RealFileSystem) Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// RealDBConnector implements DBConnector using psql.
type RealDBConnector struct{}

func (r *RealDBConnector) TestConnection(host string, port int, user, password, dbName string) error {
	env := map[string]string{"PGPASSWORD": password}
	c := exec.Command("psql", "-h", host, "-p", strconv.Itoa(port), "-U", user, "-d", dbName, "-c", "SELECT 1")
	c.Env = os.Environ()
	for k, v := range env {
		c.Env = append(c.Env, k+"="+v)
	}
	out, err := c.CombinedOutput()
	if err != nil {
		return fmt.Errorf("connection failed: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

func (r *RealDBConnector) TableCount(host string, port int, user, password, dbName string) (int, error) {
	env := map[string]string{"PGPASSWORD": password}
	c := exec.Command("psql", "-h", host, "-p", strconv.Itoa(port), "-U", user, "-d", dbName,
		"-t", "-A", "-c", "SELECT count(*) FROM information_schema.tables WHERE table_schema='public'")
	c.Env = os.Environ()
	for k, v := range env {
		c.Env = append(c.Env, k+"="+v)
	}
	out, err := c.CombinedOutput()
	if err != nil {
		return 0, fmt.Errorf("query failed: %s", strings.TrimSpace(string(out)))
	}
	count, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		return 0, fmt.Errorf("unexpected output: %s", string(out))
	}
	return count, nil
}

// envDefault returns the value of key from env map, or fallback if not present/empty.
func envDefault(env map[string]string, key, fallback string) string {
	if v, ok := env[key]; ok && v != "" {
		return v
	}
	return fallback
}
