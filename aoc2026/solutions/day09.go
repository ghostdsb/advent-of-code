package solutions

import (
	"fmt"
	"math/bits"
	"strings"
)

func Day09(input string) {
	fmt.Println("--- Day 09 ---")

	part1 := solveDay09Part1(input)
	fmt.Printf("Part 1: %v\n", part1)

	part2 := solveDay09Part2(input)
	fmt.Printf("Part 2: %v\n", part2)
}

// 4-bit direction flags
const (
	dirN uint8 = 1 << iota // 0001
	dirE                   // 0010
	dirS                   // 0100
	dirW                   // 1000
)

// The 6 valid 2-port trace shapes
const (
	pipeV = dirN | dirS // '|'
	pipeH = dirE | dirW // '-'
	pipeF = dirS | dirE // 'F'
	pipe7 = dirS | dirW // '7'
	pipeL = dirN | dirE // 'L'
	pipeJ = dirN | dirW // 'J'
)

type dirSpec struct {
	flag uint8
	opp  uint8
	dr   int
	dc   int
}

var allDirs = [4]dirSpec{
	{flag: dirN, opp: dirS, dr: -1, dc: 0},
	{flag: dirE, opp: dirW, dr: 0, dc: 1},
	{flag: dirS, opp: dirN, dr: 1, dc: 0},
	{flag: dirW, opp: dirE, dr: 0, dc: -1},
}

var allShapes = [6]uint8{pipeV, pipeH, pipeF, pipe7, pipeL, pipeJ}

// Bitmask over indices 0..5 of allShapes (0b111111 = 63 represents all 6 shapes)
const allShapesMask uint8 = (1 << 6) - 1

var baseCost = [6]int64{
	2,  // pipeV '|'
	3,  // pipeH '-'
	5,  // pipeF 'F'
	7,  // pipe7 '7'
	11, // pipeL 'L'
	13, // pipeJ 'J'
}

func charToShapeMask(ch byte) uint8 {
	switch ch {
	case '|':
		return 1 << 0
	case '-':
		return 1 << 1
	case 'F':
		return 1 << 2
	case '7':
		return 1 << 3
	case 'L':
		return 1 << 4
	case 'J':
		return 1 << 5
	default:
		return 0
	}
}

func solveDay09Part1(input string) int64 {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	rows := len(lines)
	if rows == 0 {
		return 0
	}
	cols := len(strings.TrimSpace(lines[0]))

	// candidates[r][c] holds a 6-bit mask of which shapes in allShapes remain possible
	candidates := make([][]uint8, rows)
	for r := 0; r < rows; r++ {
		line := strings.TrimSpace(lines[r])
		candidates[r] = make([]uint8, cols)
		for c := 0; c < cols; c++ {
			switch line[c] {
			case '#':
				candidates[r][c] = 0
			case '.':
				candidates[r][c] = allShapesMask
			default:
				candidates[r][c] = charToShapeMask(line[c])
			}
		}
	}

	// Propagate edge-port constraints until fixed point
	changed := true
	for changed {
		changed = false

		for r := 0; r < rows; r++ {
			for c := 0; c < cols; c++ {
				mask := candidates[r][c]
				// Skip obstructions (0 bits) and already-resolved tiles (1 bit)
				if bits.OnesCount8(mask) <= 1 {
					continue
				}

				for _, d := range allDirs {
					nr, nc := r+d.dr, c+d.dc

					// Check whether neighbor can or must connect back via d.opp
					canConnect := false
					mustConnect := false

					if nr >= 0 && nr < rows && nc >= 0 && nc < cols && candidates[nr][nc] != 0 {
						nMask := candidates[nr][nc]
						mustConnect = true
						for i := 0; i < 6; i++ {
							if nMask&(1<<i) != 0 {
								if allShapes[i]&d.opp != 0 {
									canConnect = true
								} else {
									mustConnect = false
								}
							}
						}
					}

					if !canConnect {
						// Neighbor cannot connect then eliminate candidates using d.flag
						for i := 0; i < 6; i++ {
							if mask&(1<<i) != 0 && allShapes[i]&d.flag != 0 {
								mask &^= 1 << i
							}
						}
					} else if mustConnect {
						// Neighbor must connect then eliminate candidates lacking d.flag
						for i := 0; i < 6; i++ {
							if mask&(1<<i) != 0 && allShapes[i]&d.flag == 0 {
								mask &^= 1 << i
							}
						}
					}
				}

				if mask != candidates[r][c] {
					candidates[r][c] = mask
					changed = true
				}
			}
		}
	}

	var totalTime int64
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			mask := candidates[r][c]
			if bits.OnesCount8(mask) == 1 {
				shapeIdx := bits.TrailingZeros8(mask)
				posFactor := int64(1 + r + 1000*c)
				totalTime += baseCost[shapeIdx] * posFactor
			}
		}
	}

	return totalTime
}

func solveDay09Part2(input string) int {
	return 0
}
