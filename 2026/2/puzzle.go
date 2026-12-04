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
	main1(inp)
	main2(inp)
}

func main1(input []byte) {
	tests := map[string]int{
		"obbvb":  16,
		"roygbv": 11,
		"vbgyor": 30,
		"vvvvvv": 35,
	}
	for test, expected := range tests {
		actual := solve1(test)
		if actual != expected {
			fmt.Printf("Test failed for input %s: expected %d, got %d\n", test, expected, actual)
		}
	}
	fmt.Println(solve1(strings.TrimSpace(string(input))))
}

func solve1(input string) int {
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

func main2(input []byte) {
	tests := map[string]int{
		"rybryb":             32,
		"vrvbvg":             33,
		"groovyyoyo":         55,
		"roygbvroygbvroygbv": 103,
	}
	for test, expected := range tests {
		actual := solve2(test)
		if actual != expected {
			fmt.Printf("Test failed for input %s: expected %d, got %d\n", test, expected, actual)
		}
	}
	fmt.Println(solve2(strings.TrimSpace(string(input))))
}

func solve2(input string) int {
	fmt.Println("solving2 for input:", input)
	var remaining int
	moveCounts := make(map[int]int)
	for _, c := range input {
		targetIdx := strings.IndexRune(waypoints, c)
		if targetIdx == -1 {
			fmt.Printf("Invalid character: %c\n", c)
			os.Exit(1)
		}
		moveCounts[targetIdx]++
		remaining++
	}
	pos := 0
	for remaining > 0 {
		currentIdx := pos % len(waypoints)
		nextMove := currentIdx
		for moveCounts[nextMove] == 0 {
			nextMove--
			if nextMove < 0 {
				nextMove = len(waypoints) - 1
			}
			if nextMove == currentIdx {
				fmt.Println("No valid moves left, but remaining > 0")
				os.Exit(1)
			}
		}
		moveCounts[nextMove]--
		remaining--
		pos = nextPos(pos, rune(waypoints[nextMove]))
	}
	return pos
}
