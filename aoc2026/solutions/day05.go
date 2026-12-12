package solutions

import (
	"fmt"
	"strconv"
	"strings"
)

func Day05(input string) {
	fmt.Println("--- Day 05 ---")

	part1 := solveDay05Part1(input)
	fmt.Printf("Part 1: %v\n", part1)

	part2 := solveDay05Part2(input)
	fmt.Printf("Part 2: %v\n", part2)
}

type ButtonOp func(val int64) int64

func ParseButton(token string) (ButtonOp, error) {
	inner := strings.TrimPrefix(strings.TrimSuffix(token, "]"), "[")
	switch {
	case inner == "oct":
		return func(val int64) int64 {
			octString := strconv.FormatInt(val, 8)
			next, _ := strconv.ParseInt(octString, 10, 64)
			return next
		}, nil
	case inner == "bksp":
		return func(val int64) int64 {
			return val / 10
		}, nil
	case strings.HasPrefix(inner, "*"):
		return func(val int64) int64 {
			num, _ := strconv.ParseInt(inner[1:], 10, 64)
			return val * num
		}, nil
	case strings.HasPrefix(inner, "/"):
		return func(val int64) int64 {
			num, _ := strconv.ParseInt(inner[1:], 10, 64)
			return val / num
		}, nil
	case strings.Contains(inner, "->"):
		numStrings := strings.Split(inner, "->")
		a, b := numStrings[0], numStrings[1]
		return func(val int64) int64 {
			num, _ := strconv.ParseInt(strings.ReplaceAll(strconv.FormatInt(val, 10), a, b), 10, 64)
			return num
		}, nil
	default:
		return func(val int64) int64 {
			if val == 0 {
				num, _ := strconv.ParseInt(inner, 10, 64)
				return num
			}
			numStr := strconv.FormatInt(val, 10) + inner
			num, _ := strconv.ParseInt(numStr, 10, 64)
			return num

		}, nil
	}
}

func solveDay05Part1(input string) int64 {
	commands := strings.Split(input, " ")
	fmt.Println(commands)
	operations := []ButtonOp{}
	for _, command := range commands {
		op, _ := ParseButton(command)
		operations = append(operations, op)
	}
	sum := int64(0)
	visited := map[int64]bool{0: true}
	queue := []int64{0}
	steps := 0
	for len(queue) > 0 && steps < 3 {
		levelSize := len(queue)
		for i := 0; i < levelSize; i++ {
			top := queue[0]
			queue = queue[1:]
			visited[top] = true
			for _, op := range operations {
				next := op(top)
				if !visited[next] {
					visited[next] = true
					queue = append(queue, next)
				}
			}
		}
		steps++
	}
	for k, _ := range visited {
		sum += k
	}
	return sum
}

func solveDay05Part2(input string) int64 {
	commands := strings.Split(input, " ")
	fmt.Println(commands)
	operations := []ButtonOp{}
	for _, command := range commands {
		op, _ := ParseButton(command)
		operations = append(operations, op)
	}
	sum := int64(0)
	visited := map[int64]bool{0: true}
	queue := []int64{0}
	for len(queue) > 0 {
		levelSize := len(queue)
		for i := 0; i < levelSize; i++ {
			top := queue[0]
			queue = queue[1:]
			visited[top] = true
			for _, op := range operations {
				next := op(top)
				if next > 9999 {
					continue
				}
				if !visited[next] {
					visited[next] = true
					queue = append(queue, next)
				}
			}
		}
	}
	for k, _ := range visited {
		sum += k
	}
	return sum
}
