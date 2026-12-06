package main

import (
	"flag"
	"fmt"
	"math"
	"strings"

	"aoc2026/utils"
)

type Point struct {
	X int
	Y int
}

type D3Map struct {
	Height int
	Width  int
	Points [][]bool
}

const POINT rune = '#'

func distance(p1 Point, p2 Point) float64 {
	return math.Sqrt(math.Pow(float64(p1.X-p2.X), 2) + math.Pow(float64(p1.Y-p2.Y), 2))
}

func pointsDistanceFrom(theMap D3Map, startingPoint Point, distance float64) []Point {
	dSquared := math.Pow(distance, 2)

	out := make([]Point, 0)

	for y := startingPoint.Y; float64(y) <= float64(startingPoint.Y)+distance; y++ {
		xExtra := 0
		if y == startingPoint.Y {
			xExtra  = 1
		}
		for x := startingPoint.X + xExtra; float64(x) <= float64(startingPoint.X)+distance; x++ {
			if theMap.Points[y][x] {
				pointSq := math.Pow(float64(x-startingPoint.X), 2) + math.Pow(float64(y-startingPoint.Y), 2)
				if dSquared == pointSq {
					out = append(out, Point{x, y})
				}
			}
		}
	}

	return out
}

func parseInput(input string) D3Map {
	lines := strings.Split(input, "\n")
	out := D3Map{
		Width:  len(lines[0]),
		Height: len(lines),
		Points: make([][]bool, len(lines)),
	}
	for y, l := range lines {
		out.Points[y] = make([]bool, out.Width)
		for x, char := range l {
			if char == POINT {
				out.Points[y][x] = true
			}
		}
	}

	return out
}

func part1(input string) int {
	// fmt.Println(input)
	theMap := parseInput(input)
	countSquares := 0
	for y := range theMap.Height {
		for x := range theMap.Width {
			// Go until we find a point
			if !theMap.Points[y][x] {
				continue
			}
			// fmt.Printf("Trying starting point %d,%d\n", x, y)
			largestPossibleSide := max(min(theMap.Height-y-1, theMap.Width-x-1), 0)
			// fmt.Printf("\tlargestPossibleSide: %d\n", largestPossibleSide)
			for diag := 1; diag <= largestPossibleSide; diag++ {
				// fmt.Printf("\tdiag %d\n", diag)
				// Techically could optimize by checking this all in one and and doing the diag first
				topRight := theMap.Points[y][x+diag]
				bottomLeft := theMap.Points[y+diag][x]
				bottomRight := theMap.Points[y+diag][x+diag]
				if bottomLeft && bottomRight && topRight {
					// fmt.Printf("!!Found square from %d,%d to %d,%d\n", x, y, x+diag, y+diag)
					countSquares++
				}
			}
		}
	}
	return countSquares
}

func part2(input string) int {
	theMap := parseInput(input)
	countSquares := 0
	for y := range theMap.Height {
		for x := range theMap.Width {
			// Go until we find a point
			if !theMap.Points[y][x] {
				continue
			}

			// Find the next point right and down
			// Determine the distance (D) to it
			// Determine the what the diagonal distance (X) would be
			// determine if there is a point that is D from point 2 and X from point 1
			// Determin if there is a point that is D from point 1 and X from point 2 (and D from point 3?)
			//
		}
	}

	return countSquares
}

func main() {
	test := flag.Bool("t", false, "use test.txt instead of input.txt")
	flag.Parse()

	file := "input.txt"
	if *test {
		file = "test.txt"
	}
	input := utils.ReadInput("day3", file)

	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}
