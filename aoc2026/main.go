package main

import (
	utils "aoc/pkg"
	"aoc/solutions"
	"flag"
	"fmt"
	"log"
)

func main() {
	// 1. Parse command line flags
	day := flag.Int("day", 1, "The day to run")
	flag.Parse()

	// 2. Define the input file path
	inputFile := fmt.Sprintf("inputs/day%02d.txt", *day)

	// 3. Read the input using a helper
	input, err := utils.ReadFile(inputFile)
	if err != nil {
		log.Fatalf("Could not read input for day %d: %v", *day, err)
	}

	// 4. Run the specific day
	// We use a switch or a map here to route to the correct function
	switch *day {
	case 1:
		solutions.Day01(input)
	case 2:
		solutions.Day02(input)
	case 3:
		solutions.Day03(input)
	case 4:
		solutions.Day04(input)
	case 5:
		solutions.Day05(input)
	case 6:
		solutions.Day06(input)
	case 7:
		solutions.Day07(input)
	case 8:
		solutions.Day08(input)
	case 9:
		solutions.Day09(input)
	default:
		fmt.Printf("Day %d not implemented yet!\n", *day)
	}
}
