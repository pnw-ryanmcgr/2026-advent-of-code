package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

// ================= GLOBALS =================

// ================= STRUCTS & METHODS =================

// ================= MAIN =================
// main reads the test and real inputs, then prints the answers for both parts.
func main() {
	// Slurp up the test input
	testInputFileContents, err := os.ReadFile("testinput")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	// Slurp up the input file
	inputFileContents, err := os.ReadFile("input")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// process & parse the test input
	testInput, err := processInput(testInputFileContents)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// process & parse the input file
	input, err := processInput(inputFileContents)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// get the answer for part 1 test input
	part1TestAnswer, err := part1(testInput)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Part 1 test answer: %d\n", part1TestAnswer)

	// get the answer for part 1
	part1Answer, err := part1(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Part 1 answer: %d\n", part1Answer)

	// get the answer for part 2
	part2Answer1, part2Answer2, err := part2(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Part 2 answer: %d,%d\n", part2Answer1, part2Answer2)
}

// ================= HELPER FUNCTIONS =================

// processInput parses the manual into an adjacency map, then unfolds it into a grid.
// Connections are not directional, so each one is stored in both directions.
func processInput(fileInput []byte) ([][]int, error) {
	input := map[int][]int{}

	// For each line in the input file
	lines := strings.Split(string(fileInput), "\n")
	for _, line := range lines {

		// skip empty lines
		if line == "" {
			continue
		}

		// split the vertex from its connections
		parts := strings.Split(line, "-")
		id, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, fmt.Errorf("error parsing id of %q: %v", line, err)
		}

		// create the datastructure for this vertex
		if _, ok := input[id]; !ok {
			input[id] = []int{}
		}

		// add the connections to the vertex
		connections := strings.Split(parts[1], ",")
		for _, conn := range connections {
			connId, err := strconv.Atoi(conn)
			if err != nil {
				return nil, fmt.Errorf("error parsing connection id %q: %v", conn, err)
			}

			// Add the connection to this vertex once.
			if !slices.Contains(input[id], connId) {
				input[id] = append(input[id], connId)
			}

			// Add this vertex to the connection's entry. Create the entry if needed.
			if _, ok := input[connId]; ok {
				input[connId] = append(input[connId], id)
			} else {
				input[connId] = []int{id}
			}
		}
	}
	return createGrid(input), nil
}

// createGrid unfolds the adjacency map into a square grid of light IDs.
// It builds the top row and left column first, then fills each inner cell
// from its top and left neighbours.
func createGrid(input map[int][]int) [][]int {
	var inputGrid = [][]int{}

	// A corner has exactly two connections. Put one in the top-left.
	// Its two neighbours start the top row and the left column.
	for k, v := range input {
		if len(v) == 2 {
			inputGrid = append(inputGrid, []int{k, v[0]})
			inputGrid = append(inputGrid, []int{v[1]})
			break
		}
	}

	// Walk along the top edge until the next corner.
	for i := 1; ; i++ {
		conns := input[inputGrid[0][i]]

		// A corner has fewer than three connections.
		if len(conns) < 3 {
			break
		}

		// The next edge cell has fewer than four connections and is not the previous cell.
		for j := 0; j < len(conns); j++ {
			if conns[j] != inputGrid[0][i-1] && len(input[conns[j]]) < 4 {
				inputGrid[0] = append(inputGrid[0], conns[j])
			}
		}
	}

	// Walk down the left edge the same way. Each cell starts a new row.
	for i := 1; ; i++ {
		conns := input[inputGrid[i][0]]

		if len(conns) < 3 {
			break
		}

		for j := 0; j < len(conns); j++ {
			if conns[j] != inputGrid[i-1][0] && len(input[conns[j]]) < 4 {
				inputGrid = append(inputGrid, []int{conns[j]})
			}
		}
	}

	// Fill the inner cells row by row.
	for col := 1; col < len(inputGrid); col++ {
		for row := 1; row < len(inputGrid[0]); row++ {

			topConns := input[inputGrid[col-1][row]]
			leftConns := input[inputGrid[col][row-1]]

			// The top and left neighbours share two connections:
			// the top-left cell and this cell. Keep this cell.
			for _, i := range topConns {
				for _, j := range leftConns {
					if i == j && i != inputGrid[col-1][row-1] {
						inputGrid[col] = append(inputGrid[col], i)
					}
				}
			}
		}
	}
	return inputGrid
}

// flipGrid returns the transpose of the grid. Rows become columns.
func flipGrid(inputGrid [][]int) [][]int {
	newGrid := [][]int{}
	for i, row := range inputGrid {
		for j, cell := range row {
			if i == 0 {
				newGrid = append(newGrid, []int{cell})
			} else {
				newGrid[j] = append(newGrid[j], cell)
			}
		}
	}
	return newGrid
}

// rotateGrid returns the grid rotated 90 degrees clockwise.
func rotateGrid(inputGrid [][]int) [][]int {
	newGrid := [][]int{}
	// The last row becomes the first column.
	for i, row := range slices.Backward(inputGrid) {
		for j, cell := range row {
			if i == (len(inputGrid) - 1) {
				newGrid = append(newGrid, []int{cell})
			} else {
				newGrid[j] = append(newGrid[j], cell)
			}
		}
	}
	return newGrid
}

// checkCorrectGridPosition reports whether lights 1, 2, and 3 are in the
// correct positions relative to each other. It also returns the grid
// position of light 1.
func checkCorrectGridPosition(grid [][]int) (bool, int, int) {
	for i, row := range grid {
		for j, _ := range row {
			if grid[i][j] == 1 {
				// The targets are 1 at 47,30, 2 at 29,59, and 3 at 56,35.
				// Measure 2 and 3 as offsets from light 1.
				if (i+29-47) > 0 && (i+56-47) < len(grid) && (j+59-30) < len(row) {
					if grid[i+29-47][j+59-30] == 2 && grid[i+56-47][j+35-30] == 3 {
						return true, i, j
					}
				}
			}
		}
	}
	return false, 0, 0
}

// ================= PART 1 =================

// part1 returns the ID of the light in the middle of the grid.
func part1(input [][]int) (int, error) {
	lenCol := len(input)
	lenRow := len(input[0])
	midCol := lenCol / 2
	midRow := lenRow / 2
	return input[midCol][midRow], nil
}

// ================= PART 2 =================

// part2 orients the grid so that lights 1, 2, and 3 are in their given
// positions, then returns the coordinates of light 2026.
func part2(input [][]int) (int, int, error) {
	grid := slices.Clone(input)
	found := false
	retCol := 0
	retRow := 0
	xOffset := 0
	yOffset := 0

	// Try each of the four rotations.
	for x := 0; x < 4; x++ {
		found, xOffset, yOffset = checkCorrectGridPosition(grid)
		if found {
			break
		} else {
			grid = rotateGrid(grid)
		}
	}

	// No match. Flip the grid and try the four rotations again.
	if !found {
		grid = flipGrid(grid)

		for x := 0; x < 4; x++ {
			found, xOffset, yOffset = checkCorrectGridPosition(grid)
			if found {
				break
			} else {
				grid = rotateGrid(grid)
			}
		}
	}

	// Shift the grid position of light 2026 by the known position of light 1.
	if found {
		for i, row := range grid {
			for j, _ := range row {
				if grid[i][j] == 2026 {
					retCol = i + (47 - xOffset)
					retRow = j + (30 - yOffset)
				}
			}
		}
	}

	return retCol, retRow, nil
}
