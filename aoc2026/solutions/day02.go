package solutions

import (
	"fmt"
	"sort"
)

func Day02(input string) {
	fmt.Println("--- Day 02 ---")

	part1 := solveDay02Part1(input)
	fmt.Printf("Part 1: %v\n", part1)

	part2 := solveDay02Part2(input)
	fmt.Printf("Part 2: %v\n", part2)
}

func solveDay02Part1(input string) int {
	waypoints := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	distance := 0
	prev := 'r'
	for _, wp := range input {
		curr := wp
		d := waypoints[curr] - waypoints[prev]
		if d <= 0 {
			d = 6 + d
		}
		distance += d
		prev = curr
	}
	return distance
}

type Waypoint struct {
	point rune
	index int
}

type Waypoints []Waypoint

func (w Waypoints) Len() int           { return len(w) }
func (w Waypoints) Less(i, j int) bool { return w[i].index > w[j].index }
func (w Waypoints) Swap(i, j int)      { w[i], w[j] = w[j], w[i] }

func solveDay02Part2(input string) int {
	waypoints := map[rune]int{
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
		'r': 6,
	}
	var wps []Waypoint
	for _, wp := range input {
		index := waypoints[wp]
		wps = append(wps, Waypoint{point: wp, index: index})
	}
	sort.Sort(Waypoints(wps))
	distance := 0
	prev := 'r'
	for _, wp := range wps {
		curr := wp.point
		d := waypoints[curr] - waypoints[prev]
		if d <= 0 {
			d = 6 + d
		}
		distance += d
		prev = curr
	}
	fmt.Println(wps)
	return distance
}
