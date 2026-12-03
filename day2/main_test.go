package main

import "testing"

func TestDay2Part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"Fully Worked", "obbvb", 16},
		{"roy g bv", "roygbv", 11},
		{"backwards", "vbgyor", 30},
		{"all v's", "vvvvvv", 35},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := part1(tc.input); got != tc.want {
				t.Errorf("part1(%s) = %d, wanted %d", tc.input, got, tc.want)
			}
		})
	}

}

func TestDay2Part2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"Fully Worked", "rybryb", 32},
		{"first", "vrvbvg", 33},
		{"groovy", "groovyyoyo", 55},
		{"big", "roygbvroygbvroygbv", 103},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := part2(tc.input); got != tc.want {
				t.Errorf("part2(%s) = %d, wanted %d", tc.input, got, tc.want)
			}
		})
	}
}
