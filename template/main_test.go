package main

import "testing"

func TestDAYPart1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"Fully Worked", "hi mom", 42},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := part1(tc.input); got != tc.want {
				t.Errorf("part1(%s) = %d, wanted %d", tc.input, got, tc.want)
			}
		})
	}
}

func TestDAYPart2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"Fully Worked", "hi mom", 42},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := part2(tc.input); got != tc.want {
				t.Errorf("part2(%s) = %d, wanted %d", tc.input, got, tc.want)
			}
		})
	}
}
