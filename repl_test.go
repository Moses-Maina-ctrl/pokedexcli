package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	//test cases
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello world ",
			expected: []string{"hello", "world"},
		},
		{
			input:    " Moses is so cool ",
			expected: []string{"Moses", "is", "so", "cool"},
		},
	}

	//
	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Expected %d, got %d", len(actual), len(c.expected))
			t.Fail()
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Expected %c , got %c", expectedWord, word)
				t.Fail()
			}
		}
	}
}
