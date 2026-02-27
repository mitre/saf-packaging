package cmd

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FakePasswordHasher implements PasswordHasher for tests.
type FakePasswordHasher struct {
	HashResult string
	HashErr    error
}

func (f *FakePasswordHasher) Hash(password string) (string, error) {
	if f.HashErr != nil {
		return "", f.HashErr
	}
	if f.HashResult != "" {
		return f.HashResult, nil
	}
	return "$2a$14$fakehash_" + password, nil
}

func (f *FakePasswordHasher) Verify(password, hash string) (bool, error) {
	return hash == "$2a$14$fakehash_"+password, nil
}

func newResetPasswordRunner(exec *FakeExecRunner, env *FakeEnvManager) (*ResetPasswordRunner, *bytes.Buffer, *bytes.Buffer) {
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	return &ResetPasswordRunner{
		Exec:   exec,
		Env:    env,
		Hasher: &FakePasswordHasher{HashResult: "$2a$14$testhash"},
		Out:    out,
		ErrOut: errOut,
	}, out, errOut
}

func TestResetPassword_GeneratedPasswordDisplayed(t *testing.T) {
	exec := &FakeExecRunner{Results: map[string]FakeExecResult{
		"psql -h": {Stdout: "UPDATE 1", ExitCode: 0},
	}}
	env := &FakeEnvManager{Env: map[string]string{
		"DATABASE_PASSWORD": "secret",
	}}
	runner, out, _ := newResetPasswordRunner(exec, env)

	err := runner.Run("admin@heimdall.local", "")
	require.NoError(t, err)
	assert.Contains(t, out.String(), "New password:")
	assert.Contains(t, out.String(), "Save this password")
}

func TestResetPassword_ProvidedValidPassword(t *testing.T) {
	exec := &FakeExecRunner{Results: map[string]FakeExecResult{
		"psql -h": {Stdout: "UPDATE 1", ExitCode: 0},
	}}
	env := &FakeEnvManager{Env: map[string]string{
		"DATABASE_PASSWORD": "secret",
	}}
	runner, out, _ := newResetPasswordRunner(exec, env)

	err := runner.Run("admin@heimdall.local", "aB1!cD2@eF3#gH4$")
	require.NoError(t, err)
	assert.Contains(t, out.String(), "Password reset for admin@heimdall.local")
	assert.NotContains(t, out.String(), "New password:")
}

func TestResetPassword_ProvidedInvalidPassword(t *testing.T) {
	exec := &FakeExecRunner{Results: map[string]FakeExecResult{}}
	env := &FakeEnvManager{Env: map[string]string{
		"DATABASE_PASSWORD": "secret",
	}}
	runner, _, errOut := newResetPasswordRunner(exec, env)

	err := runner.Run("admin@heimdall.local", "short")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "password validation failed")
	assert.Contains(t, errOut.String(), "complexity requirements")
}

func TestResetPassword_NoDatabasePassword(t *testing.T) {
	exec := &FakeExecRunner{Results: map[string]FakeExecResult{}}
	env := &FakeEnvManager{Env: map[string]string{}}
	runner, _, _ := newResetPasswordRunner(exec, env)

	err := runner.Run("admin@heimdall.local", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "DATABASE_PASSWORD not set")
}

func TestResetPassword_UserNotFound(t *testing.T) {
	exec := &FakeExecRunner{Results: map[string]FakeExecResult{
		"psql -h": {Stdout: "UPDATE 0", ExitCode: 0},
	}}
	env := &FakeEnvManager{Env: map[string]string{
		"DATABASE_PASSWORD": "secret",
	}}
	runner, _, _ := newResetPasswordRunner(exec, env)

	err := runner.Run("nobody@example.com", "aB1!cD2@eF3#gH4$")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no user found")
}

func TestResetPassword_PsqlFailure(t *testing.T) {
	exec := &FakeExecRunner{Results: map[string]FakeExecResult{
		"psql -h": {Stdout: "", ExitCode: 1, Err: fmt.Errorf("connection refused")},
	}}
	env := &FakeEnvManager{Env: map[string]string{
		"DATABASE_PASSWORD": "secret",
	}}
	runner, _, _ := newResetPasswordRunner(exec, env)

	err := runner.Run("admin@heimdall.local", "aB1!cD2@eF3#gH4$")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "database update failed")
}
