package main

import (
	"flag"
	"fmt"
	"strings"

	"aoc2026/utils"
)

func part1(input string) int {
	// fmt.Println(input)
	currentLetter := 'r'

	letterMap := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	distance := 0
	for _, ins := range input {
		if ins == currentLetter {
			// fmt.Printf("%c=>%c: delta 6\n", currentLetter, ins)
			distance += 6
		} else {
			currentNumber := letterMap[currentLetter]
			nextNumber := letterMap[ins]
			delta := nextNumber - currentNumber
			if delta < 0 {
				delta += 6
			}
			// fmt.Printf("%c=>%c: delta %d\n", currentLetter, ins, delta)
			distance += delta
		}

		currentLetter = ins
	}
	return distance
}

func part2(input string) int {
	// fmt.Println(input)
	currentLetter := 'r'

	letterMap := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	letterCount := make(map[rune]int)
	for _, letter := range input {
		letterCount[letter]++
	}

	var outputBuffer strings.Builder
	outputBuffer.Grow(len(input))

	distinctLetters := len(letterCount)

	for range distinctLetters {
		outputBuffer.WriteString(strings.Repeat(string(currentLetter), letterCount[currentLetter]))

		delete(letterCount, currentLetter)

		currentNumber := letterMap[currentLetter]
		nextLetter := currentLetter
		nextDistance := 0
		// Now figure out which letter should be next
		for potential := range letterCount {
			nextNumber := letterMap[potential]
			delta := nextNumber - currentNumber
			if delta < 0 {
				delta += 6
			}
			if delta > nextDistance {
				nextLetter = potential
				nextDistance = delta
			}
		}
		// fmt.Printf("chose %c as next letter (%d from %c)\n", nextLetter, nextDistance, currentLetter)
		currentLetter = nextLetter
	}
	outputBuffer.WriteString(strings.Repeat(string(currentLetter), letterCount[currentLetter]))
	sorted := outputBuffer.String()
	// fmt.Printf("Sorted string: %s\n", sorted)

	return part1(sorted)
}

func main() {
	test := flag.Bool("t", false, "use test.txt instead of input.txt")
	flag.Parse()

	file := "input.txt"
	if *test {
		file = "test.txt"
	}
	input := utils.ReadInput("day2", file)

	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}
