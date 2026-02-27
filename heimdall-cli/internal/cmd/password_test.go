package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidatePassword_TooShort(t *testing.T) {
	rules := DefaultPasswordRules()
	errs := ValidatePassword("Aa1!short", rules)
	assert.NotEmpty(t, errs)
	assert.Contains(t, errs[0], "at least 15 characters")
}

func TestValidatePassword_MissingClasses(t *testing.T) {
	rules := DefaultPasswordRules()
	// Only lowercase, long enough
	errs := ValidatePassword("abcdefghijklmnopqrst", rules)
	assert.NotEmpty(t, errs)
	found := false
	for _, e := range errs {
		if contains(e, "lowercase, uppercase") {
			found = true
		}
	}
	assert.True(t, found, "expected character class error")
}

func TestValidatePassword_ConsecutiveSameClass(t *testing.T) {
	rules := DefaultPasswordRules()
	// 4 consecutive lowercase = violation (maxConsecutive is 4)
	errs := ValidatePassword("AAAAbbbb1111!@#$", rules)
	assert.NotEmpty(t, errs)
	found := false
	for _, e := range errs {
		if contains(e, "consecutive") {
			found = true
		}
	}
	assert.True(t, found, "expected consecutive class error")
}

func TestValidatePassword_Valid(t *testing.T) {
	rules := DefaultPasswordRules()
	// Interleaved: no 4+ consecutive same class
	errs := ValidatePassword("aB1!cD2@eF3#gH4$", rules)
	assert.Empty(t, errs)
}

func TestValidatePassword_ExactlyAtConsecutiveLimit(t *testing.T) {
	rules := DefaultPasswordRules() // MaxConsecutive=4
	// 3 consecutive lowercase is OK
	errs := ValidatePassword("abcD1!efG2@hiJ3#k", rules)
	assert.Empty(t, errs)
}

func TestGeneratePassword_PassesValidation(t *testing.T) {
	rules := DefaultPasswordRules()
	pw, err := GeneratePassword(rules)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(pw), 20)
	errs := ValidatePassword(pw, rules)
	assert.Empty(t, errs, "generated password should pass validation: %s", pw)
}

func TestGeneratePassword_MultipleDifferent(t *testing.T) {
	rules := DefaultPasswordRules()
	pw1, err := GeneratePassword(rules)
	require.NoError(t, err)
	pw2, err := GeneratePassword(rules)
	require.NoError(t, err)
	assert.NotEqual(t, pw1, pw2, "two generated passwords should differ")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchSubstr(s, substr)
}

func searchSubstr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
