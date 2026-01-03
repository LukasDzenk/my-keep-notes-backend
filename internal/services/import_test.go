package services

import (
	"testing"
)

func TestConvertGoogleColor(t *testing.T) {
	testCases := []struct {
		input    string
		expected string
	}{
		{"DEFAULT", "default"},
		{"WHITE", "default"},
		{"RED", "red"},
		{"ORANGE", "orange"},
		{"YELLOW", "yellow"},
		{"GREEN", "green"},
		{"TEAL", "teal"},
		{"BLUE", "blue"},
		{"DARK_BLUE", "darkblue"},
		{"PURPLE", "purple"},
		{"PINK", "pink"},
		{"BROWN", "brown"},
		{"GRAY", "gray"},
		{"GREY", "gray"},
		{"UNKNOWN", "default"},
		{"", "default"},
	}

	for _, tc := range testCases {
		result := convertGoogleColor(tc.input)
		if result != tc.expected {
			t.Errorf("convertGoogleColor(%s): expected %s, got %s", tc.input, tc.expected, result)
		}
	}
}

