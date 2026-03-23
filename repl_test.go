package main

import (
	"fmt"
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
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
		}
	}
}
