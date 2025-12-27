package tools

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "hi  my   name is  Matt  ",
			expected: []string{"hi", "my", "name", "is", "matt"},
		},
		{
			input:    "HeLlo SpoNGeBoB sqUaRePanTS  ",
			expected: []string{"hello", "spongebob", "squarepants"},
		},
	}

	for _, c := range cases {
		actual := CleanInput(c.input)

		assertCorrectSliceLength(t, actual, c.expected)

		for i := range actual {
			got := actual[i]
			want := c.expected[i]

			assertCorrectWord(t, got, want)
		}
	}
}

func assertCorrectWord(t *testing.T, got, want string) {
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func assertCorrectSliceLength(t *testing.T, got, want []string) {
	if len(got) != len(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
