package solutions

import (
	"fmt"
	"strings"
)

func Day03(input string) {
	fmt.Println("--- Day 03 ---")

	part1 := solveDay03Part1(input)
	fmt.Printf("Part 1: %v\n", part1)

	part2 := solveDay03Part2(input)
	fmt.Printf("Part 2: %v\n", part2)
}

func solveDay03Part1(input string) int {
	batteries := strings.Split(input, "\n")
	for _, battery := range batteries {
		fmt.Printf("Battery: %s\n", battery)
	}

	return 0
}

func solveDay03Part2(input string) int {
	return 0
}
