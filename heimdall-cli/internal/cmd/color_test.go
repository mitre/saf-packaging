package cmd

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUseColor_FalseWhenNoColorSet(t *testing.T) {
	os.Setenv("NO_COLOR", "1")
	defer os.Unsetenv("NO_COLOR")
	assert.False(t, UseColor(), "UseColor should return false when NO_COLOR is set")
}

func TestAnsi_PlainTextWhenNoColor(t *testing.T) {
	os.Setenv("NO_COLOR", "1")
	defer os.Unsetenv("NO_COLOR")
	assert.Equal(t, "hello", ansi("32", "hello"), "ansi should return plain text when NO_COLOR is set")
}

func TestGreen_NoColor(t *testing.T) {
	os.Setenv("NO_COLOR", "1")
	defer os.Unsetenv("NO_COLOR")
	assert.Equal(t, "hello", Green("hello"))
}

func TestRed_NoColor(t *testing.T) {
	os.Setenv("NO_COLOR", "1")
	defer os.Unsetenv("NO_COLOR")
	assert.Equal(t, "hello", Red("hello"))
}

func TestYellow_NoColor(t *testing.T) {
	os.Setenv("NO_COLOR", "1")
	defer os.Unsetenv("NO_COLOR")
	assert.Equal(t, "hello", Yellow("hello"))
}

func TestCyan_NoColor(t *testing.T) {
	os.Setenv("NO_COLOR", "1")
	defer os.Unsetenv("NO_COLOR")
	assert.Equal(t, "hello", Cyan("hello"))
}

func TestBold_NoColor(t *testing.T) {
	os.Setenv("NO_COLOR", "1")
	defer os.Unsetenv("NO_COLOR")
	assert.Equal(t, "hello", Bold("hello"))
}

func TestDim_NoColor(t *testing.T) {
	os.Setenv("NO_COLOR", "1")
	defer os.Unsetenv("NO_COLOR")
	assert.Equal(t, "hello", Dim("hello"))
}

func TestOk_NoColor(t *testing.T) {
	os.Setenv("NO_COLOR", "1")
	defer os.Unsetenv("NO_COLOR")
	result := Ok("passed")
	assert.Contains(t, result, "\u2713")
	assert.Contains(t, result, "passed")
}

func TestWarn_NoColor(t *testing.T) {
	os.Setenv("NO_COLOR", "1")
	defer os.Unsetenv("NO_COLOR")
	result := Warn("caution")
	assert.Contains(t, result, "\u26a0")
	assert.Contains(t, result, "caution")
}

func TestFail_NoColor(t *testing.T) {
	os.Setenv("NO_COLOR", "1")
	defer os.Unsetenv("NO_COLOR")
	result := Fail("error")
	assert.Contains(t, result, "\u2717")
	assert.Contains(t, result, "error")
}

func TestSkip_NoColor(t *testing.T) {
	os.Setenv("NO_COLOR", "1")
	defer os.Unsetenv("NO_COLOR")
	result := Skip("skipped")
	assert.Contains(t, result, "\u25cb")
	assert.Contains(t, result, "skipped")
}
