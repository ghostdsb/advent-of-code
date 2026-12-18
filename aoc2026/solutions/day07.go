package solutions

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func Day07(input string) {
	fmt.Println("--- Day 07 ---")

	part1 := SolveDay07Part1(input)
	fmt.Printf("Part 1: %v\n", part1)

	part2 := SolveDay07Part2(input)
	fmt.Printf("Part 2: %v\n", part2)
}

type Point struct {
	X, Y int64
}

func (p Point) print() string {
	return fmt.Sprintf("%d,%d", p.X, p.Y)
}

type Equation struct {
	terms map[string]float64
	rhsX  float64
	rhsY  float64
}

func ParseInstruction(input string) map[string]Point {
	var eqs []Equation
	varIdx := make(map[string]int)
	var vars []string

	getVar := func(name string) int {
		if idx, ok := varIdx[name]; ok {
			return idx
		}
		idx := len(vars)
		varIdx[name] = idx
		vars = append(vars, name)
		return idx
	}

	for _, line := range strings.Split(strings.TrimSpace(input), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		switch {
		case parts[2] == "at":
			p := getCoordinates(parts[3])
			getVar(parts[0])
			eqs = append(eqs, Equation{
				terms: map[string]float64{parts[0]: 1},
				rhsX:  float64(p.X),
				rhsY:  float64(p.Y),
			})
		case parts[3] == "from":
			d := getCoordinates(parts[2])
			getVar(parts[0])
			getVar(parts[4])
			eqs = append(eqs, Equation{
				terms: map[string]float64{parts[0]: 1, parts[4]: -1},
				rhsX:  float64(d.X),
				rhsY:  float64(d.Y),
			})
		case parts[2] == "between":
			getVar(parts[0])
			getVar(parts[3])
			getVar(parts[5])
			eqs = append(eqs, Equation{
				terms: map[string]float64{parts[0]: 2, parts[3]: -1, parts[5]: -1},
				rhsX:  0,
				rhsY:  0,
			})
		}
	}

	numVars := len(vars)
	numEqs := len(eqs)

	mat := make([][]float64, numEqs)
	for i, eq := range eqs {
		row := make([]float64, numVars+2)
		for name, coeff := range eq.terms {
			row[varIdx[name]] += coeff
		}
		row[numVars] = eq.rhsX
		row[numVars+1] = eq.rhsY
		mat[i] = row
	}

	pivotRow := 0
	pivotColForRow := make([]int, numEqs)
	for i := range pivotColForRow {
		pivotColForRow[i] = -1
	}

	for col := 0; col < numVars && pivotRow < numEqs; col++ {
		bestRow := pivotRow
		for r := pivotRow + 1; r < numEqs; r++ {
			if math.Abs(mat[r][col]) > math.Abs(mat[bestRow][col]) {
				bestRow = r
			}
		}
		if math.Abs(mat[bestRow][col]) < 1e-9 {
			continue
		}

		mat[pivotRow], mat[bestRow] = mat[bestRow], mat[pivotRow]
		pivotVal := mat[pivotRow][col]
		for c := col; c < numVars+2; c++ {
			mat[pivotRow][c] /= pivotVal
		}

		for r := 0; r < numEqs; r++ {
			if r != pivotRow && math.Abs(mat[r][col]) > 1e-9 {
				factor := mat[r][col]
				for c := col; c < numVars+2; c++ {
					mat[r][c] -= factor * mat[pivotRow][c]
				}
			}
		}

		pivotColForRow[pivotRow] = col
		pivotRow++
	}

	coordinates := make(map[string]Point)
	for r := 0; r < pivotRow; r++ {
		col := pivotColForRow[r]
		if col == -1 {
			continue
		}
		unique := true
		for c := col + 1; c < numVars; c++ {
			if math.Abs(mat[r][c]) > 1e-7 {
				unique = false
				break
			}
		}
		if unique {
			coordinates[vars[col]] = Point{
				X: int64(math.Round(mat[r][numVars])),
				Y: int64(math.Round(mat[r][numVars+1])),
			}
		}
	}

	return coordinates
}

func getCoordinates(coordinateStr string) Point {
	coord := strings.Split(coordinateStr, ",")
	x, _ := strconv.ParseInt(coord[0], 10, 64)
	y, _ := strconv.ParseInt(coord[1], 10, 64)
	return Point{X: x, Y: y}
}

func SolveDay07Part1(input string) string {
	coordinates := ParseInstruction(input)
	shovel := coordinates["SHOVEL"].print()
	return shovel
}

func SolveDay07Part2(input string) string {
	coordinates := ParseInstruction(input)
	x := coordinates["X"].print()
	return x
}
