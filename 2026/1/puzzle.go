package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {
	f, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer f.Close()

	m := map[int]int{}
	var nums []int

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if err := scanner.Err(); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		line := scanner.Text()
		num, err := strconv.Atoi(line)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		m[num]++
		if m[num] == 1 {
			nums = append(nums, num)
		}
	}
	sort.Slice(nums, func(i, j int) bool { return m[nums[i]] < m[nums[j]] })
	fmt.Println(nums[0] * nums[1] * nums[2])
}
