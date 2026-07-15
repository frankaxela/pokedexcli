package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{"Hello World", []string{"hello", "world"}},
		{"   Leading and trailing spaces   ", []string{"leading", "and", "trailing", "spaces"}},
		{"Multiple   spaces   between words", []string{"multiple", "spaces", "between", "words"}},
		{"Mixed CASE Input", []string{"mixed", "case", "input"}},
		{"Special characters !@#$%^&*()", []string{"special", "characters", "!@#$%^&*()"}},
	}

	for _, test := range cases {
		result := cleanInput(test.input)
		if len(result) != len(test.expected) {
			t.Errorf("cleanInput(%q) = %v; expected %v", test.input, result, test.expected)
			continue
		}
		for i := 0; i < len(result); i++ {
			if result[i] != test.expected[i] {
				t.Errorf("cleanInput(%q) = %v; expected %v", test.input, result, test.expected)
				break
			}
		}
	}
}
