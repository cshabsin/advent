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
	inp, err = os.ReadFile("input.txt")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	lines := strings.Split(strings.TrimSpace(string(inp)), "\n")
	fmt.Println(solve1(lines))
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
	var grid [][]bool
	for _, line := range input {
		var row []bool
		for _, c := range line {
			row = append(row, c == '#')
		}
		grid = append(grid, row)
	}
	var numSquares int
	for y := 0; y < len(grid); y++ {
		for x := 0; x < len(grid[y]); x++ {
			for sqSize := 1; sqSize < len(grid)-y && sqSize < len(grid[y])-x; sqSize++ {
				if grid[y][x] && grid[y+sqSize][x+sqSize] && grid[y+sqSize][x] && grid[y][x+sqSize] {
					numSquares++
				}
			}
		}
	}
	// Implement the logic to solve the puzzle based on the input lines.
	// This is a placeholder implementation and should be replaced with the actual logic.
	return numSquares // Placeholder return value
}
