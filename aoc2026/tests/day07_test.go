package solutions

import (
	"aoc/solutions"
	"testing"
)

func TestSolveDay07Part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: ``,
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := solutions.SolveDay07Part1(tt.input); got != tt.want {
				t.Errorf("solveDay07Part1() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSolveDay07Part2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: ``,
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := solutions.SolveDay07Part2(tt.input); got != tt.want {
				t.Errorf("solveDay07Part2() = %v, want %v", got, tt.want)
			}
		})
	}
}
