package solutions

import (
	"fmt"
	"strconv"
	"strings"
)

func Day01(input string) {
	fmt.Println("--- Day 01 ---")

	part1 := solveDay01Part1(input)
	fmt.Printf("Part 1: %v\n", part1)

	part2 := solveDay01Part2(input)
	fmt.Printf("Part 2: %v\n", part2)
}

func solveDay01Part1(input string) int {
	reading := 50
	password := 0
	rotations := strings.Split(input, "\n")
	for _, rotation := range rotations {
		direction := rotation[0]
		steps, _ := strconv.Atoi(rotation[1:])
		if direction == 'L' {
			reading -= steps
		} else if direction == 'R' {
			reading += steps
		}
		reading = mod(reading, 100)
		if reading == 0 {
			password += 1
		}
	}
	return password
}

func solveDay01Part2(input string) int {
	reading := 50
	zeros := 0
	rotations := strings.Split(input, "\n")
	for _, rotation := range rotations {
		direction := rotation[0]
		steps, _ := strconv.Atoi(rotation[1:])
		zeros += steps / 100
		steps %= 100
		if direction == 'L' {
			reading -= steps
			if reading < 0 {
				reading += 100
				if reading+steps != 100 {
					zeros += 1
				}
			} else if reading == 0 {
				zeros += 1
			}
		} else if direction == 'R' {
			reading += steps
			if reading > 99 {
				reading -= 100
				if reading-steps != 0 {
					zeros += 1
				}
			} else if reading == 0 {
				zeros += 1
			}
		}

	}
	return zeros
}

func mod(a, b int) int {
	return (a%b + b) % b
}
