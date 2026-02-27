package cmd

import (
	"bytes"
	"fmt"
	"os"
	"testing"
)

// executeCommand runs the root command with the given args and captures output.
func executeCommand(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	root := NewRootCmd()
	outBuf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	root.SetOut(outBuf)
	root.SetErr(errBuf)
	root.SetArgs(args)
	err = root.Execute()
	return outBuf.String(), errBuf.String(), err
}

// --- Fake implementations for testing ---

// FakeExecRunner records calls and returns pre-configured results.
type FakeExecRunner struct {
	Calls   []FakeExecCall
	Results map[string]FakeExecResult
}

type FakeExecCall struct {
	Name string
	Args []string
	Env  map[string]string
}

type FakeExecResult struct {
	Stdout   string
	ExitCode int
	Err      error
}

func (f *FakeExecRunner) Run(name string, args ...string) (string, int, error) {
	f.Calls = append(f.Calls, FakeExecCall{Name: name, Args: args})
	key := name
	if len(args) > 0 {
		key = fmt.Sprintf("%s %s", name, args[0])
	}
	if r, ok := f.Results[key]; ok {
		return r.Stdout, r.ExitCode, r.Err
	}
	return "", 0, nil
}

func (f *FakeExecRunner) RunWithEnv(env map[string]string, name string, args ...string) (string, int, error) {
	f.Calls = append(f.Calls, FakeExecCall{Name: name, Args: args, Env: env})
	key := name
	if len(args) > 0 {
		key = fmt.Sprintf("%s %s", name, args[0])
	}
	if r, ok := f.Results[key]; ok {
		return r.Stdout, r.ExitCode, r.Err
	}
	return "", 0, nil
}

// FakeSystemdRunner records systemd operations.
type FakeSystemdRunner struct {
	ActiveServices map[string]bool
	Properties     map[string]string
	Actions        []string
}

func (f *FakeSystemdRunner) IsActive(service string) (bool, error) {
	return f.ActiveServices[service], nil
}
func (f *FakeSystemdRunner) Start(service string) error {
	f.Actions = append(f.Actions, "start:"+service)
	return nil
}
func (f *FakeSystemdRunner) Stop(service string) error {
	f.Actions = append(f.Actions, "stop:"+service)
	return nil
}
func (f *FakeSystemdRunner) Restart(service string) error {
	f.Actions = append(f.Actions, "restart:"+service)
	return nil
}
func (f *FakeSystemdRunner) Enable(service string) error {
	f.Actions = append(f.Actions, "enable:"+service)
	return nil
}
func (f *FakeSystemdRunner) EnableNow(service string) error {
	f.Actions = append(f.Actions, "enable-now:"+service)
	return nil
}
func (f *FakeSystemdRunner) Reload(service string) error {
	f.Actions = append(f.Actions, "reload:"+service)
	return nil
}
func (f *FakeSystemdRunner) ShowProperty(service, property string) (string, error) {
	key := service + ":" + property
	return f.Properties[key], nil
}

// FakeEnvManager stores env in memory.
type FakeEnvManager struct {
	Env  map[string]string
	Path string
}

func (f *FakeEnvManager) ReadEnv() (map[string]string, error) {
	if f.Env == nil {
		return map[string]string{}, nil
	}
	cp := make(map[string]string, len(f.Env))
	for k, v := range f.Env {
		cp[k] = v
	}
	return cp, nil
}
func (f *FakeEnvManager) WriteEnvKey(key, value string) error {
	if f.Env == nil {
		f.Env = make(map[string]string)
	}
	f.Env[key] = value
	return nil
}
func (f *FakeEnvManager) WriteEnvFile(entries map[string]string) error {
	f.Env = entries
	return nil
}
func (f *FakeEnvManager) GetEnvFilePath() string {
	if f.Path != "" {
		return f.Path
	}
	return "/etc/heimdall-server/backend.env"
}

// FakeFileSystem records file operations in memory.
type FakeFileSystem struct {
	Files map[string][]byte
	Dirs  map[string]bool
}

func NewFakeFileSystem() *FakeFileSystem {
	return &FakeFileSystem{
		Files: make(map[string][]byte),
		Dirs:  make(map[string]bool),
	}
}

func (f *FakeFileSystem) ReadFile(path string) ([]byte, error) {
	data, ok := f.Files[path]
	if !ok {
		return nil, os.ErrNotExist
	}
	return data, nil
}
func (f *FakeFileSystem) WriteFile(path string, data []byte, _ os.FileMode) error {
	f.Files[path] = data
	return nil
}
func (f *FakeFileSystem) Stat(path string) (os.FileInfo, error) {
	if _, ok := f.Files[path]; ok {
		return nil, nil // simplified; real tests may need full FileInfo
	}
	return nil, os.ErrNotExist
}
func (f *FakeFileSystem) CopyFile(src, dst string) error {
	data, ok := f.Files[src]
	if !ok {
		return os.ErrNotExist
	}
	f.Files[dst] = append([]byte(nil), data...)
	return nil
}
func (f *FakeFileSystem) MkdirAll(path string, _ os.FileMode) error {
	f.Dirs[path] = true
	return nil
}
func (f *FakeFileSystem) TempDir(prefix string) (string, error) {
	dir := "/tmp/" + prefix + "-fake"
	f.Dirs[dir] = true
	return dir, nil
}
func (f *FakeFileSystem) RemoveAll(path string) error {
	delete(f.Dirs, path)
	for k := range f.Files {
		if len(k) >= len(path) && k[:len(path)] == path {
			delete(f.Files, k)
		}
	}
	return nil
}
func (f *FakeFileSystem) Exists(path string) bool {
	_, ok := f.Files[path]
	if ok {
		return true
	}
	_, ok = f.Dirs[path]
	return ok
}
