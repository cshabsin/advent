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

	// 	lines = strings.Split(strings.TrimSpace(string(`....#..
	// .......
	// #......
	// .......
	// ......#
	// .......
	// ..#....`)), "\n")
	// lines = []string{
	// 	"#...#",
	// 	".....",
	// 	".....",
	// 	".....",
	// 	"#...#",
	// }
	// grid := parseGrid(lines)
	// fmt.Println(grid)
	// fmt.Println("checkOff: ", checkOff(grid, 4, 0, 2, 4))
	// os.Exit(0)

	inp, err = os.ReadFile("test_inputs2.txt")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	run_tests2(inp)
	fmt.Println(solve2(lines))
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

func parseGrid(input []string) [][]bool {
	var grid [][]bool
	for _, line := range input {
		var row []bool
		for _, c := range line {
			row = append(row, c == '#')
		}
		grid = append(grid, row)
	}
	return grid
}

func solve1(input []string) int {
	grid := parseGrid(input)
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
	return numSquares
}

func run_tests2(input []byte) {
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
			got := solve2(lines)
			if got != want {
				fmt.Printf("Test failed for input\n%v\n--- expected %d, got %d\n", strings.Join(lines, "\n"), want, got)
			}
			lines = nil
		}
		lines = append(lines, line)
	}
}

func solve2(input []string) int {
	// fmt.Println("processing:\n", strings.Join(input, "\n"))
	grid := parseGrid(input)
	var numSquares int
	for y := 0; y < len(grid); y++ {
		for x := 0; x < len(grid[y]); x++ {
			// what offsets do we need to use here? yOff and xOff are the offsets from the current position to the next corner of the square. We need to check that all four corners are true.
			for yOff := 0; y+yOff < len(grid); yOff++ {
				for xOff := 1; x+xOff < len(grid[y]); xOff++ {
					if checkOff(grid, x, y, xOff, yOff) {
						// fmt.Println("found square at", x, y, "with offsets", xOff, yOff)
						numSquares++
					}
				}
			}
		}
	}
	return numSquares
}

func getVal(grid [][]bool, x, y int) bool {
	if y < 0 || y >= len(grid) || x < 0 || x >= len(grid[y]) {
		return false
	}
	return grid[y][x]
}

func checkOff(grid [][]bool, x, y, xOff, yOff int) bool {
	if xOff == 0 && yOff == 0 {
		return false
	}
	if !getVal(grid, x, y) {
		// fmt.Println("checkOff1: false at", x, y)
		return false
	}
	if !getVal(grid, x+xOff, y+yOff) {
		// fmt.Println("checkOff2: false at", x+xOff, y+yOff)
		return false
	}
	if !getVal(grid, x+xOff-yOff, y+yOff+xOff) {
		// fmt.Println("checkOff3: false at", x+xOff-yOff, y+yOff+xOff)
		return false
	}
	if !getVal(grid, x-yOff, y+xOff) {
		// fmt.Println("checkOff4: false at", x-yOff, y+xOff)
		return false
	}
	return true
}
