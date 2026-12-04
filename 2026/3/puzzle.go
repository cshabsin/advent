package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const waypoints = "roygbv"

func main() {
	inp, err := os.ReadFile("test_inputs.txt")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	run_tests(inp)
}

func run_tests(input []byte) {
	want := 0
	var lines []string
	for _, line := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		if after, found := strings.CutPrefix(line, "--- "); found {
			var err error
			want, err = strconv.Atoi(after)
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
			lines = nil
			continue
		}
		if line == "" {
			if lines == nil {
				continue
			}
			got := solve1(lines)
			if got != want {
				fmt.Printf("Test failed for input\n%v\n--- expected %d, got %d\n", strings.Join(lines, "\n"), want, got)
			}
			lines = nil
		}
		lines = append(lines, line)
	}
}

func solve1(input []string) int {
	// Implement the logic to solve the puzzle based on the input lines.
	// This is a placeholder implementation and should be replaced with the actual logic.
	return 0 // Placeholder return value
}
