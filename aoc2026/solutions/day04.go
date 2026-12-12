package solutions

import (
	"fmt"
	"strings"
)

func Day04(input string) {
	fmt.Println("--- Day 04 ---")

	part1 := solveDay04Part1(input)
	fmt.Printf("Part 1: %v\n", part1)

	part2 := solveDay04Part2(input)
	fmt.Printf("Part 2: %v\n", part2)
}

func solveDay04Part1(input string) int {
	total := 0
	for _, line := range strings.Split(input, "\n") {
		n := len(line)
		for p := 1; p <= n; p++ {
			slots := make([]byte, p)
			found := true
			for i := 0; i < n; i++ {
				ch := line[i]
				if ch == '?' {
					continue
				}
				c := i % p
				if slots[c] == 0 {
					slots[c] = ch
				} else if slots[c] != ch {
					found = false
					break
				}
			}
			if found {
				// fmt.Println(p)
				total += p
				break
			}
		}
	}
	return total
}

func solveDay04Part2(input string) int {
	input = strings.ReplaceAll(input, "\n", "")
	total := solveDay04Part1(input)
	return total
}
