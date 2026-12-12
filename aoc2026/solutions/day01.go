package solutions

import (
	"container/heap"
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

type Item struct {
	key   int
	count int
}

type MaxHeap []Item

func (m MaxHeap) Len() int           { return len(m) }
func (m MaxHeap) Less(i, j int) bool { return m[i].count < m[j].count }
func (m MaxHeap) Swap(i, j int)      { m[i], m[j] = m[j], m[i] }
func (m *MaxHeap) Push(x any) {
	*m = append(*m, x.(Item))
}
func (m *MaxHeap) Pop() any {
	old := *m
	n := len(old)
	last := old[n-1]
	*m = old[:n-1]
	return last
}

func solveDay01Part1(input string) int {
	mp := make(map[int]int)
	for _, numstr := range strings.Split(input, "\n") {
		if num, err := strconv.Atoi(numstr); err == nil {
			mp[num]++
		}
	}
	mxheap := MaxHeap{}
	heap.Init(&mxheap)
	for k, v := range mp {
		heap.Push(&mxheap, Item{key: k, count: v})
	}
	ans := 1
	for i := 0; i < 3; i++ {
		item := heap.Pop(&mxheap).(Item)
		ans *= item.key
		fmt.Println(item)
	}
	fmt.Println(ans)
	return ans
}

func solveDay01Part2(input string) int {
	return -1
}
