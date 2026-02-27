package cmd

import "os"

// ExecRunner runs external commands.
type ExecRunner interface {
	Run(name string, args ...string) (stdout string, exitCode int, err error)
	RunWithEnv(env map[string]string, name string, args ...string) (stdout string, exitCode int, err error)
}

// SystemdRunner manages systemd services.
type SystemdRunner interface {
	IsActive(service string) (bool, error)
	Start(service string) error
	Stop(service string) error
	Restart(service string) error
	Enable(service string) error
	EnableNow(service string) error
	Reload(service string) error
	ShowProperty(service, property string) (string, error)
}

// EnvManager reads and writes backend.env.
type EnvManager interface {
	ReadEnv() (map[string]string, error)
	WriteEnvKey(key, value string) error
	WriteEnvFile(entries map[string]string) error
	GetEnvFilePath() string
}

// FileSystem abstracts file I/O.
type FileSystem interface {
	ReadFile(path string) ([]byte, error)
	WriteFile(path string, data []byte, perm os.FileMode) error
	Stat(path string) (os.FileInfo, error)
	CopyFile(src, dst string) error
	MkdirAll(path string, perm os.FileMode) error
	TempDir(prefix string) (string, error)
	RemoveAll(path string) error
	Exists(path string) bool
}

// PasswordHasher hashes passwords.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, hash string) (bool, error)
}

// DBConnector tests database connectivity.
type DBConnector interface {
	TestConnection(host string, port int, user, password, dbName string) error
	TableCount(host string, port int, user, password, dbName string) (int, error)
}
