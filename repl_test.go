package main

import (
	"kalman77/pokedexcli/repl"
	"testing"
)

type Case struct {
	input    string
	expected []string
}

func TestCleanInput(t *testing.T) {
	cases := []Case{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		}}

	for _, c := range cases {
		actual := repl.CleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("Got: %v, expected: %v.\nFailed! length of arrays do not match!", actual, c.expected)
			continue
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("Got: %v, expected: %v.\nFailed! words do not match!", word, expectedWord)
			}
		}
	}

}
