package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestRestore_RestoresConfigAndDB(t *testing.T) {
	fs := NewFakeFileSystem()
	// Simulate the archive file exists
	fs.Files["/tmp/backup.tar.gz"] = []byte("fake-archive")
	// After tar extraction, simulate the extracted files
	// The restore reads env AFTER copying, so we set it in FakeEnvManager
	fs.Files["/tmp/heimdall-restore--fake/backend.env"] = []byte("PORT=3000\nDATABASE_PASSWORD=secret\n")
	fs.Files["/tmp/heimdall-restore--fake/database.sql"] = []byte("-- SQL dump")

	exec := &FakeExecRunner{Results: map[string]FakeExecResult{
		"tar xzf":  {Stdout: "", ExitCode: 0},
		"chown root:heimdall": {Stdout: "", ExitCode: 0},
		"psql -h":  {Stdout: "", ExitCode: 0},
	}}

	out := new(bytes.Buffer)
	r := &RestoreRunner{
		Exec: exec,
		Env: &FakeEnvManager{
			Env: map[string]string{
				"DATABASE_PASSWORD": "secret",
				"DATABASE_HOST":     "localhost",
				"DATABASE_PORT":     "5432",
				"DATABASE_USERNAME": "postgres",
				"DATABASE_NAME":     "heimdall-server-production",
			},
			Path: "/etc/heimdall-server/backend.env",
		},
		FS:     fs,
		Out:    out,
		ErrOut: new(bytes.Buffer),
	}

	err := r.Run("/tmp/backup.tar.gz")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "Config:   restored") {
		t.Errorf("expected config restored message, got: %s", output)
	}
	if !strings.Contains(output, "Restart the service") {
		t.Errorf("expected restart reminder, got: %s", output)
	}
}

func TestRestore_CallsPsqlWithCorrectArgs(t *testing.T) {
	fs := NewFakeFileSystem()
	fs.Files["/tmp/backup.tar.gz"] = []byte("fake")
	fs.Files["/tmp/heimdall-restore--fake/backend.env"] = []byte("x=y\n")
	fs.Files["/tmp/heimdall-restore--fake/database.sql"] = []byte("SQL")

	exec := &FakeExecRunner{Results: map[string]FakeExecResult{
		"tar xzf":  {Stdout: "", ExitCode: 0},
		"chown root:heimdall": {Stdout: "", ExitCode: 0},
		"psql -h":  {Stdout: "", ExitCode: 0},
	}}

	r := &RestoreRunner{
		Exec: exec,
		Env: &FakeEnvManager{
			Env: map[string]string{
				"DATABASE_PASSWORD": "pass123",
				"DATABASE_HOST":     "db.host",
				"DATABASE_PORT":     "5433",
				"DATABASE_USERNAME": "admin",
				"DATABASE_NAME":     "testdb",
			},
			Path: "/etc/heimdall-server/backend.env",
		},
		FS:     fs,
		Out:    new(bytes.Buffer),
		ErrOut: new(bytes.Buffer),
	}

	_ = r.Run("/tmp/backup.tar.gz")

	found := false
	for _, call := range exec.Calls {
		if call.Name == "psql" {
			found = true
			if call.Env["PGPASSWORD"] != "pass123" {
				t.Errorf("expected PGPASSWORD=pass123, got: %s", call.Env["PGPASSWORD"])
			}
			args := strings.Join(call.Args, " ")
			if !strings.Contains(args, "-h db.host") {
				t.Errorf("expected -h db.host: %s", args)
			}
			if !strings.Contains(args, "-d testdb") {
				t.Errorf("expected -d testdb: %s", args)
			}
			break
		}
	}
	if !found {
		t.Error("psql was not called")
	}
}

func TestRestore_MissingArchive(t *testing.T) {
	fs := NewFakeFileSystem()
	r := &RestoreRunner{
		Exec:   &FakeExecRunner{},
		Env:    &FakeEnvManager{},
		FS:     fs,
		Out:    new(bytes.Buffer),
		ErrOut: new(bytes.Buffer),
	}

	err := r.Run("/nonexistent/backup.tar.gz")
	if err == nil {
		t.Fatal("expected error for missing archive")
	}
	if !strings.Contains(err.Error(), "file not found") {
		t.Errorf("expected file not found error, got: %v", err)
	}
}

func TestRestore_CorruptArchive(t *testing.T) {
	fs := NewFakeFileSystem()
	fs.Files["/tmp/bad.tar.gz"] = []byte("corrupt")

	exec := &FakeExecRunner{Results: map[string]FakeExecResult{
		"tar xzf": {Stdout: "", ExitCode: 1},
	}}

	r := &RestoreRunner{
		Exec:   exec,
		Env:    &FakeEnvManager{},
		FS:     fs,
		Out:    new(bytes.Buffer),
		ErrOut: new(bytes.Buffer),
	}

	err := r.Run("/tmp/bad.tar.gz")
	if err == nil {
		t.Fatal("expected error for corrupt archive")
	}
	if !strings.Contains(err.Error(), "failed to extract") {
		t.Errorf("expected extract error, got: %v", err)
	}
}

func TestRestore_SkipsDBWithoutPassword(t *testing.T) {
	fs := NewFakeFileSystem()
	fs.Files["/tmp/backup.tar.gz"] = []byte("fake")
	fs.Files["/tmp/heimdall-restore--fake/backend.env"] = []byte("PORT=3000\n")
	fs.Files["/tmp/heimdall-restore--fake/database.sql"] = []byte("SQL")

	exec := &FakeExecRunner{Results: map[string]FakeExecResult{
		"tar xzf":  {Stdout: "", ExitCode: 0},
		"chown root:heimdall": {Stdout: "", ExitCode: 0},
	}}

	out := new(bytes.Buffer)
	r := &RestoreRunner{
		Exec: exec,
		Env: &FakeEnvManager{
			Env:  map[string]string{},
			Path: "/etc/heimdall-server/backend.env",
		},
		FS:     fs,
		Out:    out,
		ErrOut: new(bytes.Buffer),
	}

	_ = r.Run("/tmp/backup.tar.gz")

	if !strings.Contains(out.String(), "skipped (no password in restored config)") {
		t.Errorf("expected skip message, got: %s", out.String())
	}
}
