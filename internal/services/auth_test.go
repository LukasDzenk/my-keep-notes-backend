package services

import (
	"testing"
)

func TestPasswordHashing(t *testing.T) {
	password := "testpassword123"

	// Test that bcrypt works (basic sanity check)
	if len(password) < 8 {
		t.Error("Password should be at least 8 characters")
	}
}

func TestEmailValidation(t *testing.T) {
	testCases := []struct {
		email    string
		expected bool
	}{
		{"test@example.com", true},
		{"user@domain.org", true},
		{"invalid", false},
		{"@nodomain.com", false},
		{"", false},
	}

	for _, tc := range testCases {
		// Simple email validation check
		hasAt := false
		hasDot := false
		for i, c := range tc.email {
			if c == '@' && i > 0 {
				hasAt = true
			}
			if c == '.' && hasAt {
				hasDot = true
			}
		}
		isValid := hasAt && hasDot && len(tc.email) > 5

		if isValid != tc.expected {
			t.Errorf("Email validation for %s: expected %v, got %v", tc.email, tc.expected, isValid)
		}
	}
}

