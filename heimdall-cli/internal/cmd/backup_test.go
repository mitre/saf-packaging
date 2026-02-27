package cmd

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestBackup_CreatesArchive(t *testing.T) {
	fs := NewFakeFileSystem()
	fs.Files["/etc/heimdall-server/backend.env"] = []byte("PORT=3000\nDATABASE_PASSWORD=secret\n")

	exec := &FakeExecRunner{Results: map[string]FakeExecResult{
		"pg_dump -h": {Stdout: "", ExitCode: 0},
		"tar czf":    {Stdout: "", ExitCode: 0},
	}}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	r := &BackupRunner{
		Exec: exec,
		Env: &FakeEnvManager{
			Env:  map[string]string{"DATABASE_PASSWORD": "secret", "DATABASE_HOST": "localhost"},
			Path: "/etc/heimdall-server/backend.env",
		},
		FS:     fs,
		Out:    out,
		ErrOut: errOut,
	}

	err := r.Run(t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "Config:   backed up") {
		t.Errorf("expected config backed up message, got: %s", output)
	}
	if !strings.Contains(output, "Backup saved to:") {
		t.Errorf("expected backup saved message, got: %s", output)
	}
}

func TestBackup_CallsPgDumpWithCorrectArgs(t *testing.T) {
	fs := NewFakeFileSystem()
	fs.Files["/etc/heimdall-server/backend.env"] = []byte("PORT=3000\n")

	exec := &FakeExecRunner{Results: map[string]FakeExecResult{
		"pg_dump -h": {Stdout: "", ExitCode: 0},
		"tar czf":    {Stdout: "", ExitCode: 0},
	}}

	r := &BackupRunner{
		Exec: exec,
		Env: &FakeEnvManager{
			Env: map[string]string{
				"DATABASE_PASSWORD": "mypass",
				"DATABASE_HOST":     "db.local",
				"DATABASE_PORT":     "5433",
				"DATABASE_USERNAME": "heimdall",
				"DATABASE_NAME":     "mydb",
			},
			Path: "/etc/heimdall-server/backend.env",
		},
		FS:     fs,
		Out:    new(bytes.Buffer),
		ErrOut: new(bytes.Buffer),
	}

	_ = r.Run(t.TempDir())

	// Find the pg_dump call
	found := false
	for _, call := range exec.Calls {
		if call.Name == "pg_dump" {
			found = true
			if call.Env["PGPASSWORD"] != "mypass" {
				t.Errorf("expected PGPASSWORD=mypass, got: %s", call.Env["PGPASSWORD"])
			}
			args := strings.Join(call.Args, " ")
			if !strings.Contains(args, "-h db.local") {
				t.Errorf("expected -h db.local in args: %s", args)
			}
			if !strings.Contains(args, "-p 5433") {
				t.Errorf("expected -p 5433 in args: %s", args)
			}
			if !strings.Contains(args, "-U heimdall") {
				t.Errorf("expected -U heimdall in args: %s", args)
			}
			if !strings.Contains(args, "mydb") {
				t.Errorf("expected mydb in args: %s", args)
			}
			break
		}
	}
	if !found {
		t.Error("pg_dump was not called")
	}
}

func TestBackup_HandlesPgDumpFailure(t *testing.T) {
	fs := NewFakeFileSystem()
	fs.Files["/etc/heimdall-server/backend.env"] = []byte("PORT=3000\n")

	exec := &FakeExecRunner{Results: map[string]FakeExecResult{
		"pg_dump -h": {Stdout: "", ExitCode: 1, Err: nil},
		"tar czf":    {Stdout: "", ExitCode: 0},
	}}

	errOut := new(bytes.Buffer)
	r := &BackupRunner{
		Exec: exec,
		Env: &FakeEnvManager{
			Env:  map[string]string{"DATABASE_PASSWORD": "secret"},
			Path: "/etc/heimdall-server/backend.env",
		},
		FS:     fs,
		Out:    new(bytes.Buffer),
		ErrOut: errOut,
	}

	_ = r.Run(t.TempDir())

	if !strings.Contains(errOut.String(), "backup FAILED") {
		t.Errorf("expected FAILED message on stderr, got: %s", errOut.String())
	}
}

func TestBackup_SkipsDBWithoutPassword(t *testing.T) {
	fs := NewFakeFileSystem()
	fs.Files["/etc/heimdall-server/backend.env"] = []byte("PORT=3000\n")

	exec := &FakeExecRunner{Results: map[string]FakeExecResult{
		"tar czf": {Stdout: "", ExitCode: 0},
	}}

	out := new(bytes.Buffer)
	r := &BackupRunner{
		Exec: exec,
		Env: &FakeEnvManager{
			Env:  map[string]string{},
			Path: "/etc/heimdall-server/backend.env",
		},
		FS:     fs,
		Out:    out,
		ErrOut: new(bytes.Buffer),
	}

	_ = r.Run(t.TempDir())

	if !strings.Contains(out.String(), "skipped (no password configured)") {
		t.Errorf("expected skip message, got: %s", out.String())
	}

	// Verify pg_dump was NOT called
	for _, call := range exec.Calls {
		if call.Name == "pg_dump" {
			t.Error("pg_dump should not be called without a password")
		}
	}
}

func TestBackup_IncludesEnvInArchive(t *testing.T) {
	fs := NewFakeFileSystem()
	envContent := []byte("PORT=3000\nDATABASE_PASSWORD=secret\n")
	fs.Files["/etc/heimdall-server/backend.env"] = envContent

	exec := &FakeExecRunner{Results: map[string]FakeExecResult{
		"pg_dump -h": {Stdout: "", ExitCode: 0},
		"tar czf":    {Stdout: "", ExitCode: 0},
	}}

	r := &BackupRunner{
		Exec: exec,
		Env: &FakeEnvManager{
			Env:  map[string]string{"DATABASE_PASSWORD": "secret"},
			Path: "/etc/heimdall-server/backend.env",
		},
		FS:     fs,
		Out:    new(bytes.Buffer),
		ErrOut: new(bytes.Buffer),
	}

	tmpDir := t.TempDir()
	_ = r.Run(tmpDir)

	// The backup copies env then tars and removes the temp dir.
	// Verify tar was called (which archives the copied env file).
	foundTar := false
	for _, call := range exec.Calls {
		if call.Name == "tar" && len(call.Args) > 0 && call.Args[0] == "czf" {
			foundTar = true
			// The archive path should be in the output dir
			if !strings.HasPrefix(call.Args[1], tmpDir) {
				t.Errorf("expected archive in %s, got: %s", tmpDir, call.Args[1])
			}
		}
	}
	if !foundTar {
		t.Error("tar should have been called to create archive")
	}

	// Verify config backed up message appeared
	out := r.Out.(*bytes.Buffer).String()
	if !strings.Contains(out, "Config:   backed up") {
		t.Errorf("expected config backed up message, got: %s", out)
	}
}

func TestBackup_ArchiveCreationFailure(t *testing.T) {
	fs := NewFakeFileSystem()
	fs.Files["/etc/heimdall-server/backend.env"] = []byte("PORT=3000\n")

	exec := &FakeExecRunner{Results: map[string]FakeExecResult{
		"tar czf": {Stdout: "", ExitCode: 1, Err: fmt.Errorf("tar failed")},
	}}

	errOut := new(bytes.Buffer)
	r := &BackupRunner{
		Exec: exec,
		Env: &FakeEnvManager{
			Env:  map[string]string{},
			Path: "/etc/heimdall-server/backend.env",
		},
		FS:     fs,
		Out:    new(bytes.Buffer),
		ErrOut: errOut,
	}

	err := r.Run(t.TempDir())
	if err == nil {
		t.Fatal("expected error when archive creation fails")
	}
}
