// Package utils holds small helpers shared across days.
package utils

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ReadInput returns the contents of inputs/<day>/<name> with trailing
// newlines trimmed. Run from the repo root (e.g. `go run ./day1`).
func ReadInput(day, name string) string {
	path := fmt.Sprintf("inputs/%s/%s", day, name)
	b, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "reading %s: %v\n", path, err)
		os.Exit(1)
	}
	return strings.TrimRight(string(b), "\n")
}

// Lines splits s into lines.
func Lines(s string) []string {
	return strings.Split(s, "\n")
}

/*
*
 */
func IntLines(s string) ([]int, error) {
	lines := Lines(s)
	out := make([]int, 0, len(lines))
	for _, ln := range lines {
		if i, err := strconv.Atoi(ln); err != nil {
			if len(strings.TrimSpace(ln)) == 0 {
				continue
			} else {
				e := fmt.Errorf("Unparsable integer input, line %q, %w", ln, err)
				fmt.Println(e.Error())
			}
		} else {
			out = append(out, i)
		}
	}
	return out, nil
}
