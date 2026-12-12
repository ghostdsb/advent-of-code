package solutions

import (
	"fmt"
	"strconv"
	"strings"
)

func Day02(input string) {
	fmt.Println("--- Day 02 ---")

	part1 := solveDay02Part1(input)
	fmt.Printf("Part 1: %v\n", part1)

	part2 := solveDay02Part2(input)
	fmt.Printf("Part 2: %v\n", part2)
}

func solveDay02Part1(input string) int {
	sumInvalidIds := 0
	ranges := strings.Split(input, ",")
	for _, r := range ranges {
		nums := strings.Split(r, "-")
		left, _ := strconv.Atoi(nums[0])
		right, _ := strconv.Atoi(nums[1])
		for num := left; num <= right; num++ {
			if isInvalidNumber(strconv.Itoa(num)) {
				sumInvalidIds += num
			}
		}
	}
	return sumInvalidIds
}

func isInvalidNumber(stringNum string) bool {
	length := len(stringNum)
	firstHalf := stringNum[:length/2]
	secondHalf := stringNum[length/2:]
	return firstHalf == secondHalf
}

func solveDay02Part2(input string) int {
	sumInvalidIds := 0
	ranges := strings.Split(input, ",")
	for _, r := range ranges {
		nums := strings.Split(r, "-")
		left, _ := strconv.Atoi(nums[0])
		right, _ := strconv.Atoi(nums[1])
		for num := left; num <= right; num++ {
			if isInvalidNumber2(strconv.Itoa(num)) {
				sumInvalidIds += num
			}
		}
	}
	return sumInvalidIds
}

func isInvalidNumber2(stringNum string) bool {
	for i := 0; i < len(stringNum)/2; i++ {
		invalid := true
		for j := i + 1; j < len(stringNum); j = j + i + 1 {
			a := stringNum[j-i-1 : j]
			if j+i+1 > len(stringNum) {
				invalid = false
				break
			}
			b := stringNum[j : j+i+1]
			if a != b {
				invalid = false
				break
			}
		}
		if invalid {
			return true
		}
	}
	return false
}
