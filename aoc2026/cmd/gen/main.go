package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"text/template"
)

func main() {
	// 1. Get the day from command line flags
	day := flag.Int("day", 1, "The day to generate code for")
	flag.Parse()

	dayStr := fmt.Sprintf("%02d", *day) // e.g., "01", "05"

	// 2. Create the input file
	inputPath := filepath.Join("inputs", fmt.Sprintf("day%s.txt", dayStr))
	createFile(inputPath, "")

	// 3. Create the solution file from a template
	solutionPath := filepath.Join("solutions", fmt.Sprintf("day%s.go", dayStr))

	// Template for the Go code
	const codeTemplate = `package solutions

import "fmt"

func Day{{.Day}}(input string) {
	fmt.Println("--- Day {{.Day}} ---")
	
	part1 := solveDay{{.Day}}Part1(input)
	fmt.Printf("Part 1: %v\n", part1)

	part2 := solveDay{{.Day}}Part2(input)
	fmt.Printf("Part 2: %v\n", part2)
}

func solveDay{{.Day}}Part1(input string) int {
	return 0
}

func solveDay{{.Day}}Part2(input string) int {
	return 0
}
`
	// Check if file exists to prevent overwriting logic
	if _, err := os.Stat(solutionPath); err == nil {
		fmt.Printf("File %s already exists. Skipping.\n", solutionPath)
	} else {
		f, err := os.Create(solutionPath)
		if err != nil {
			panic(err)
		}
		defer f.Close()

		tmpl, _ := template.New("code").Parse(codeTemplate)
		tmpl.Execute(f, struct{ Day string }{Day: dayStr})
		fmt.Printf("Created %s\n", solutionPath)
	}

	// 4. Remind user to update main.go
	fmt.Println("--------------------------------------------------")
	fmt.Printf("Done! Don't forget to add this to your main.go switch:\n")
	fmt.Printf("case %d:\n\tsolutions.Day%s(input)\n", *day, dayStr)
	fmt.Println("--------------------------------------------------")
}

func createFile(path, content string) {
	if _, err := os.Stat(path); err == nil {
		fmt.Printf("File %s already exists. Skipping.\n", path)
		return
	}

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		panic(err)
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		panic(err)
	}
	fmt.Printf("Created %s\n", path)
}
