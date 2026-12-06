package main

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParseInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  D3Map
	}{
		{"One 1", `
#...#
.....
.....
.....
#...#`, D3Map{
			Width:  5,
			Height: 5,
			Points: [][]bool{
				{true, false, false, false, true},
				{false, false, false, false, false},
				{false, false, false, false, false},
				{false, false, false, false, false},
				{true, false, false, false, true},
			},
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := parseInput(strings.TrimPrefix(tc.input, "\n"))
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("parseInput(%q) difference: %s\n", tc.input, diff)
			}
		})
	}
}

func TestPointsDistanceFrom(t *testing.T) {
	tests := []struct {
		name          string
		theMap        D3Map
		startingPoint Point
		distance      float64
		want          []Point
	}{
		{"Tiny", D3Map{Height: 1, Width: 1, Points: [][]bool{{true, true}, {true, true}}}, Point{0, 0}, 1, []Point{{1, 0}, {0, 1}}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := pointsDistanceFrom(tc.theMap, tc.startingPoint, tc.distance)
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("pointsDistanceFrom(%#v, %#v, %f)=>%#v\n  difference: %s\n", tc.theMap, tc.startingPoint, tc.distance, got, diff)
			}
		})
	}
}

func TestDay3Part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"Tiny", `
##
##`, 1},
		{"One 1", `
#...#
.....
.....
.....
#...#`, 1},
		{"One 2", `
.#..#
.....
.....
.#..#
.....`, 1},
		{"One 3", `
.....
.....
.##..
.##..
.....`, 1},
		{"One 4", `
#.###
.##.#
##.##
.#.#.
.##.#`, 1},
		{"Two 1", `
#..#
.##.
.##.
#..#`, 2},
		{"Two 2", `
#...#
.....
..#.#
.....
#.#.#`, 2},
		{"Two 3", `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#`, 2},
		{"Two 4", `
.##..
.##.#
.....
#.##.
..##.`, 2},
		{"Four small, one large", `
#.#.#
.....
#.#.#
.....
#.#.#`, 5},
		{"Full 5x5 grid", `
#####
#####
#####
#####
#####`, 30},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := part1(strings.TrimPrefix(tc.input, "\n")); got != tc.want {
				t.Errorf("part1(%q) = %d, wanted %d", tc.input, got, tc.want)
			}
		})
	}
}

func TestDay3Part2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"One 1", `
#...#
.....
.....
.....
#...#`, 1},
		{"One 2", `
.#...
....#
.....
#....
...#.`, 1},
		{"One 3", `
..#..
.....
#...#
.....
..#..`, 1},
		{"One 4", `
....#..
.......
#......
.......
......#
.......
..#....`, 1},
		{"Six 1", `
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`, 6},
		{"Six 2", `
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`, 6},
		{"Five", `
#.###
.##.#
##.##
.#.#.
.##.#`, 5},
		{"Full 7x7 grid", `
#######
#######
#######
#######
#######
#######
#######`, 196},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := part2(strings.TrimPrefix(tc.input, "\n")); got != tc.want {
				t.Errorf("part2(%q) = %d, wanted %d", tc.input, got, tc.want)
			}
		})
	}
}
