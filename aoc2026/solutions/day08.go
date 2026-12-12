package solutions

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func Day08(input string) {
	fmt.Println("--- Day 08 ---")

	lines := strings.Split(input, "\n")
	seed := strings.Split(lines[0], ": ")[1]
	passwordStart, _ := strconv.ParseInt(strings.Split(lines[1], ": ")[1], 10, 64)
	passwordLength, _ := strconv.ParseInt(strings.Split(lines[2], ": ")[1], 10, 64)

	situation := situation{
		seed:   seed,
		start:  passwordStart,
		length: passwordLength,
	}

	part1 := solveDay08Part1(situation)
	fmt.Printf("Part 1: %v\n", part1)

	part2 := solveDay08Part2(situation)
	fmt.Printf("Part 2: %v\n", part2)
}

type situation struct {
	seed          string
	start, length int64
}

func getPassword(sit situation) string {
	step := 0
	for len(sit.seed) < int(sit.start)+int(sit.length) {
		suff := sit.seed[step : 1+2*step]
		sit.seed += reverseString(suff)
		step += 1
	}
	return sit.seed[sit.start-1 : sit.start+sit.length-1]
}

func reverseString(base string) string {
	ret := ""
	for i := len(base) - 1; i >= 0; i-- {
		ret += string(base[i])
	}
	return ret
}

func charAt(seed string, k int64) byte {
	L0 := int64(len(seed))

	for k > L0 {
		d := k - L0
		n := int64((math.Sqrt(float64(8*d+1)) - 1) / 2)

		for n*(n+1)/2 < d {
			n++
		}
		for (n-1)*n/2 >= d {
			n--
		}

		prevLen := L0 + (n-1)*n/2
		offset := k - prevLen
		k = 2*n - offset
	}

	return seed[k-1]
}

func extractPassword(sit situation) string {
	buf := make([]byte, sit.length)
	for i := int64(0); i < sit.length; i++ {
		buf[i] = charAt(sit.seed, sit.start+i)
	}
	return string(buf)
}

func solveDay08Part1(sit situation) string {
	pass := getPassword(sit)
	return pass
}

func solveDay08Part2(sit situation) string {
	sit.start += 100000000000000
	pass := extractPassword(sit)
	return pass
}
