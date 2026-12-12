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

type coord struct {
	r int
	c int
}

func solveDay03Part1(input string) int {
	treeMap := make(map[coord]bool)
	n := 0
	for r, row := range strings.Split(input, "\n") {
		n += 1
		for c, val := range row {
			if val == '#' {
				treeMap[coord{r: r, c: c}] = true
			}
		}
	}
	squares := 0
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if treeMap[coord{r: i, c: j}] == false {
				continue
			}
			for s := 1; s < n; s++ {
				a, b, c := coord{r: i, c: j + s},
					coord{r: i + s, c: j},
					coord{r: i + s, c: j + s}

				if treeMap[a] && treeMap[b] && treeMap[c] {
					squares += 1
				}
			}
		}
	}
	return squares
}

func solveDay03Part2(input string) int {
	squares := countAllSquares(strings.Split(input, "\n"))
	return squares
}

// pack encodes (r, c) into a single uint64 for fast map lookups.
func pack(r, c int) uint64 {
	return (uint64(uint32(r)) << 32) | uint64(uint32(c))
}

func countAllSquares(grid []string) int {
	type point struct{ r, c int }

	var pts []point
	pointSet := make(map[uint64]struct{})

	for r, row := range grid {
		for c := 0; c < len(row); c++ {
			if row[c] == '#' {
				pts = append(pts, point{r, c})
				pointSet[pack(r, c)] = struct{}{}
			}
		}
	}

	count := 0
	n := len(pts)

	for i := 0; i < n; i++ {
		r1, c1 := pts[i].r, pts[i].c
		for j := 0; j < n; j++ {
			if i == j {
				continue
			}
			r2, c2 := pts[j].r, pts[j].c

			dr := r2 - r1
			dc := c2 - c1

			// Rotate vector (dr, dc) 90 degrees clockwise -> (-dc, dr)
			p3 := pack(r2-dc, c2+dr)
			p4 := pack(r1-dc, c1+dr)

			if _, ok3 := pointSet[p3]; ok3 {
				if _, ok4 := pointSet[p4]; ok4 {
					count++
				}
			}
		}
	}

	return count / 4
}
