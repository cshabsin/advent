package main

import (
	"fmt"
	"os"
	"strings"
)

const waypoints = "roygbv"

func main() {
	inp, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	tests := map[string]int{
		"obbvb":  16,
		"roygbv": 11,
		"vbgyor": 30,
		"vvvvvv": 35,
	}
	for test, expected := range tests {
		actual := solve(test)
		if actual != expected {
			fmt.Printf("Test failed for input %s: expected %d, got %d\n", test, expected, actual)
		}
	}
	fmt.Println(solve(strings.TrimSpace(string(inp))))
}

func solve(input string) int {
	pos := 0
	for _, c := range input {
		pos = nextPos(pos, c)
	}
	// Implement the logic to solve the puzzle based on the input string.
	// This is a placeholder implementation and should be replaced with the actual logic.
	return pos // Placeholder return value
}

func nextPos(current int, target rune) int {
	targetIdx := strings.IndexRune(waypoints, target)
	if targetIdx == -1 {
		fmt.Printf("Invalid character: %c\n", target)
		os.Exit(1)
	}
	currentIdx := current % len(waypoints)
	if currentIdx == targetIdx {
		return current + len(waypoints)
	}
	if currentIdx < targetIdx {
		return current + (targetIdx - currentIdx)
	}
	return current + (len(waypoints) - currentIdx + targetIdx)
}
