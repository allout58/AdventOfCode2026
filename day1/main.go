package main

import (
	"cmp"
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"

	"aoc2026/utils"
)

func part1(input string) (int, error) {
	lines, err := utils.IntLines(input)
	if err != nil {
		return 0, err
	}
	counts := make(map[int]int)

	for _, l := range lines {
		counts[l]++
	}

	keys := slices.SortedStableFunc(maps.Keys(counts), func(i, j int) int {
		return cmp.Compare(counts[i], counts[j])
	})

	k1, k2, k3 := keys[0], keys[1], keys[2]

	fmt.Println(keys)
	fmt.Println(counts)
	fmt.Printf("Top keys: %d %d %d\n", k1, k2, k3)

	return k1 * k2 * k3, nil
}

func part2(input string) int {
	lines := strings.Split(input, "\n")
	counts := make(map[string]int)

	for _, l := range lines {
		counts[l] = counts[l] + 1
	}

	// Sort them
	keys := make([]string, 0, len(counts))

	for key := range counts {
		keys = append(keys, key)
	}
	sort.SliceStable(keys, func(i, j int) bool {
		return counts[keys[i]] < counts[keys[j]]
	})

	k1, k2, k3 := keys[0], keys[1], keys[2]

	fmt.Println(keys)
	fmt.Println(counts)
	fmt.Printf("Top keys: %s %s %s\n", k1, k2, k3)

	n1, err := strconv.Atoi(k1)
	if err != nil {
		fmt.Println(err)
		return 0
	}
	n2, err := strconv.Atoi(k2)
	if err != nil {
		fmt.Println(err)
		return 0
	}
	n3, err := strconv.Atoi(k3)
	if err != nil {
		fmt.Println(err)
		return 0
	}

	return n1 * n2 * n3
}

func main() {
	test := flag.Bool("t", false, "use test.txt instead of input.txt")
	flag.Parse()

	file := "input.txt"
	if *test {
		file = "test.txt"
	}
	input := utils.ReadInput("day1", file)

	p1, err := part1(input)
	if err != nil {
		e := fmt.Errorf("Error in part 1: %w", err)
		fmt.Println(e.Error())
		os.Exit(1)
	}
	fmt.Println("Part 1:", p1)

	fmt.Println("Part 2:", part2(input))
}
