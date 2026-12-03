package main

import (
	"flag"
	"fmt"

	"aoc2026/utils"
)

func part1(input string) int {
	return 0
}

func part2(input string) int {
	return 0
}

func main() {
	test := flag.Bool("t", false, "use test.txt instead of input.txt")
	flag.Parse()

	file := "input.txt"
	if *test {
		file = "test.txt"
	}
	input := utils.ReadInput("DAY", file)

	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}
