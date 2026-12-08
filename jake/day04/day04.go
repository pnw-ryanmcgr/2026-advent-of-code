package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

// ================= GLOBALS =================

// The colors to try for a '?' instruction.
var colors = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

// ================= MAIN =================
func main() {
	// Slurp up the input file
	inputFileContents, err := os.ReadFile("input")
	if err != nil {
		log.Fatal(err)
	}

	// process & parse the input file
	input, err := processInput(inputFileContents)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// get the answer for part 1
	part1Answer := part1(input)
	fmt.Printf("Part 1 answer: %d\n", part1Answer)

	// get the answer for part 2
	part2Answer := part2(input)
	fmt.Printf("Part 2 answer: %d\n", part2Answer)
}

// ================= HELPER FUNCTIONS =================

// processInput makes one barcode (slice of runes) from each line.
func processInput(fileInput []byte) ([][]rune, error) {
	var input = [][]rune{}

	// For each line in the input file
	lines := strings.Split(string(fileInput), "\n")
	for _, line := range lines {

		// skip empty lines
		if line == "" {
			continue
		}

		input = append(input, []rune(line))

	}
	return input, nil
}

// checkValidInstructions returns true if the repeated instructions
// produce the barcode.
func checkValidInstructions(instructions []rune, barcode []rune) bool {
	if len(instructions) < 1 {
		return false
	}

	// j is the instruction position. It wraps to 0 to repeat.
	j := 0
	for _, cell := range barcode {

		// A '?' in the barcode matches any color.
		if cell != '?' {

			// A '?' in the instructions is replaced by each color in turn.
			// and then re-checked against the barcode (recursively)
			if instructions[j] == '?' {
				for _, color := range colors {
					candidateInstructions := slices.Clone(instructions)
					candidateInstructions[j] = color
					if checkValidInstructions(candidateInstructions, barcode) {
						return true
					}
				}
				return false
			} else if instructions[j] != cell {
				return false
			}
		}

		// increment the instruction index
		j++

		// wrap back to 0 if the instruction index is out of bounds
		if j == len(instructions) {
			j = 0
		}
	}
	return true
}

// ================= PART 1 =================

// part1 sums the shortest instruction length for each barcode.
func part1(input [][]rune) int {
	totalInstructions := 0

	for _, row := range input {
		// The first N cells are the only candidate of length N
		for cellIdx, _ := range row {
			instructions := slices.Clone(row[:cellIdx+1])
			if checkValidInstructions(instructions, row) {
				totalInstructions += len(instructions)
				break
			}
		}
	}

	return totalInstructions
}

// ================= PART 2 =================

// part2 joins all lines into one barcode, then does the part 1 search.
func part2(input [][]rune) int {
	totalInstructions := 0
	totalCode := []rune{}

	for _, row := range input {
		for _, cell := range row {
			totalCode = append(totalCode, cell)
		}
	}

	for idx, _ := range totalCode {
		instructions := slices.Clone(totalCode[:idx+1])
		if checkValidInstructions(instructions, totalCode) {
			totalInstructions += len(instructions)
			break
		}
	}

	return totalInstructions
}
