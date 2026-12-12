package solutions

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func Day06(input string) {
	fmt.Println("--- Day 06 ---")

	part1 := solveDay06Part1(input)
	fmt.Printf("Part 1: %v\n", part1)

	part2 := solveDay06Part2(input)
	fmt.Printf("Part 2: %v\n", part2)
}

func solveDay06Part1(input string) int64 {
	// fmt.Println(input)
	adj := createAdj(input)
	var lights int64
	lights = int64(len(adj))
	corners := findCorners(adj)
	centerDistance := int64(math.Sqrt(float64(lights))) - 1
	potentialsList := [][]int64{}
	for i := 0; i < 3; i++ {
		distanceMap := createDistanceMap(adj, corners[i])
		potentials := findPotentials(distanceMap, centerDistance)
		potentialsList = append(potentialsList, potentials)
	}
	center := findCenter(potentialsList)
	return center
}

type Node struct {
	light    int64
	distance int64
}

func createAdj(input string) map[int64][]int64 {
	adj := make(map[int64][]int64)
	for _, node := range strings.Split(input, "\n") {
		path := strings.Split(node, "-")
		destinations := strings.Split(path[1], ",")
		u, _ := strconv.ParseInt(path[0], 10, 64)
		for _, destination := range destinations {
			stop, _ := strconv.ParseInt(destination, 10, 64)
			adj[u] = append(adj[u], stop)
			adj[stop] = append(adj[stop], u)
		}
	}
	return adj
}

func findCorners(adj map[int64][]int64) []int64 {
	var corners []int64
	for k, v := range adj {
		if len(v) == 2 {
			corners = append(corners, k)
		}
	}
	return corners
}

func createDistanceMap(adj map[int64][]int64, corner int64) map[int64]int64 {
	q := []Node{{light: corner, distance: 0}}
	distance := make(map[int64]int64)
	visited := make(map[int64]bool)
	for len(q) > 0 {
		n := len(q)
		for i := 0; i < n; i++ {
			top := q[0]
			q = q[1:]
			visited[top.light] = true
			for _, stop := range adj[top.light] {
				if !visited[stop] {
					dist := top.distance + 1
					distance[stop] = dist
					visited[stop] = true
					q = append(q, Node{light: stop, distance: dist})
				}
			}
		}
	}
	return distance
}

func findPotentials(distanceMap map[int64]int64, targetDistance int64) []int64 {
	potentials := []int64{}
	for k, dist := range distanceMap {
		if dist == targetDistance {
			potentials = append(potentials, k)
		}
	}
	return potentials
}

func findCenter(potentialsList [][]int64) int64 {
	freq := make(map[int64]int)
	for _, potentials := range potentialsList {
		for _, potential := range potentials {
			freq[potential]++
		}
	}
	for k, v := range freq {
		if v == len(potentialsList) {
			return k
		}
	}
	return -1
}

func solveDay06Part2(input string) int64 {
	adj := createAdj(input)
	local := reconstructLocalCoords(adj)
	result := mapTargetCoord(local[1], local[2], local[3],
		Point2D{X: 47, Y: 30},
		Point2D{X: 29, Y: 59},
		Point2D{X: 56, Y: 35},
		local[2026],
	)
	fmt.Println(result)
	return 0
}

type Point2D struct {
	X, Y int64
}

func reconstructLocalCoords(adj map[int64][]int64) map[int64]Point2D {
	n := int64(math.Round(math.Sqrt(float64(len(adj)))))
	corners := findCorners(adj)

	corner0 := corners[0]
	dist0 := createDistanceMap(adj, corner0)

	var corner1 int64
	for _, c := range corners[1:] {
		if dist0[c] == n-1 {
			corner1 = c
			break
		}
	}
	dist1 := createDistanceMap(adj, corner1)

	local := make(map[int64]Point2D, len(adj))
	for id := range adj {
		d0 := dist0[id]
		d1 := dist1[id]
		r := (d0 + d1 - (n - 1)) / 2
		c := d0 - r
		local[id] = Point2D{X: r, Y: c}
	}
	return local
}

func mapTargetCoord(
	l1, l2, l3 Point2D,
	t1, t2, t3 Point2D,
	queryLocal Point2D,
) Point2D {
	dr2, dc2 := l2.X-l1.X, l2.Y-l1.Y
	dr3, dc3 := l3.X-l1.X, l3.Y-l1.Y

	det := dr2*dc3 - dc2*dr3

	dx2, dx3 := t2.X-t1.X, t3.X-t1.X
	aNum := dx2*dc3 - dc2*dx3
	bNum := dr2*dx3 - dx2*dr3

	dy2, dy3 := t2.Y-t1.Y, t3.Y-t1.Y
	dNum := dy2*dc3 - dc2*dy3
	eNum := dr2*dy3 - dy2*dy3

	qr := queryLocal.X - l1.X
	qc := queryLocal.Y - l1.Y

	targetX := t1.X + (aNum*qr+bNum*qc)/det
	targetY := t1.Y + (dNum*qr+eNum*qc)/det

	return Point2D{X: targetX, Y: targetY}
}
