package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

// ================= GLOBALS =================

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

// procesInput takes the entire bytestring from the file
// and transforms it into a datastructure suitable for processing
func processInput(fileInput []byte) ([][]rune, error) {
	var forest = [][]rune{}

	// For each line in the input file
	lines := strings.Split(string(fileInput), "\n")
	for _, line := range lines {

		// skip empty lines
		if line == "" {
			continue
		}

		// convert each line to a slice of runes then
		// append that slice of runes as a row in the forest grid
		forest = append(forest, []rune(line))

	}
	return forest, nil
}

// ================= PART 1 =================
func part1(input [][]rune) int {
	totalSquares := 0

	// iterate through every cell in the grid
	for rowIdx, row := range input {
		for cellIdx, cell := range row {
			if cell == '#' {
				totalSquares += getSquares(input, cellIdx, rowIdx)
			}
		}
	}

	return totalSquares
}

func getSquares(input [][]rune, x int, y int) int {
	squares := 0
	colLen := len(input)
	rowLen := len(input[0])

	// Assuming there's a tree at the given x and y,
	// check every possible square that could be made with
	// this cell as the top left corner
	for offset := 1; ; offset++ {
		xOffset := x + offset
		yOffset := y + offset
		if yOffset < colLen && xOffset < rowLen {

			// check if all the corners are trees
			if input[y][x] == '#' &&
				input[yOffset][x] == '#' &&
				input[y][xOffset] == '#' &&
				input[yOffset][xOffset] == '#' {

				// we found a square!
				squares++
			}
		} else {
			break
		}
	}
	return squares
}

// ================= PART 2 =================
func part2(input [][]rune) int {
	totalSquares := 0

	// iterate through every cell in the grid
	for rowIdx, row := range input {
		for cellIdx, cell := range row {
			if cell == '#' {
				totalSquares += getRotatedSquares(input, cellIdx, rowIdx)
			}
		}
	}

	return totalSquares
}

func getRotatedSquares(input [][]rune, x int, y int) int {
	squares := 0
	colLen := len(input)
	rowLen := len(input[0])

	// Assuming there's a tree at the given x and y,
	// check every possible square that could be made with
	// this cell as the top left corner
	for offset := 1; offset < rowLen && offset < colLen; offset++ {
		xOffset := x + offset
		yOffset := y + offset

		// check every possible rotation of the square
		for rotation := 0; rotation < offset; rotation++ {

			// skip to the next iteration if our indicies go out of bounds
			if x-rotation >= 0 && yOffset < colLen && xOffset-rotation < rowLen {

				// check if all the corners are trees
				if input[y][x] == '#' &&
					input[yOffset-rotation][x-rotation] == '#' &&
					input[y+rotation][xOffset-rotation] == '#' &&
					input[yOffset][xOffset-rotation*2] == '#' {

					// we found a square!
					squares++
				}
			}
		}
	}
	return squares
}
