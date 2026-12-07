package main

import (
	"fmt"
	"strings"

	aocutils "github.com/Matt-Ivey/go-aoc-utils"
)

const debug = 1

type getter interface {
	retrieveValue() bool
}

type coord struct {
	x int
	y int
}

func (c coord) retrieveValue(grid [][]string) string { return grid[c.y][c.x] }

type square struct {
	topLeft     coord
	topRight    coord
	bottomLeft  coord
	bottomRight coord
}

type test struct {
	grid    string
	squares int
}

var tests = []test{
	{squares: 1, grid: `
##
##`},

	{squares: 1, grid: `
#...#
.....
.....
.....
#...#`},

	{squares: 1, grid: `
.#..#
.....
.....
.#..#`},

	{squares: 1, grid: `
.....
.....
.....
.##..
.##..
.....`},

	{squares: 1, grid: `
#.###
.##.#
##.##
.#.#.
.##.#`},

	{squares: 2, grid: `
#..#
.##.
.##.
#..#`},

	{squares: 2, grid: `
#...#
.....
..#.#
.....
#.#.#`},

	{squares: 2, grid: `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#`},
	{squares: 2, grid: `
.##..
.##.#
.....:
#.##.
..##.`},

	{squares: 5, grid: `
#.#.#
.....
#.#.#
.....
#.#.#`},

	{squares: 30, grid: `
#####
#####
#####
#####
#####`},
}

func prepInput(input string) [][]string {
	z := [][]string{}
	lines := strings.Split(input, "\n")
	for x := range lines {
		if lines[x] != "" {
			z = append(z, strings.Split(lines[x], ""))
		}
	}
	return z
}

func findSquares(input [][]string) []square {
	var maxSquareSize int
	var squares []square
	if len(input) < len(input[0]) {
		maxSquareSize = len(input) + 1
	} else {
		maxSquareSize = len(input[0]) + 1
	}
	for squareSize := 2; squareSize < maxSquareSize; squareSize++ {
		for yIdx := 0; yIdx < len(input)-squareSize+1; yIdx++ {
			for xIdx := 0; xIdx < len(input[yIdx])-squareSize+1; xIdx++ {
				square := square{
					topLeft: coord{
						x: xIdx,
						y: yIdx,
					},
					topRight: coord{
						x: xIdx + squareSize - 1,
						y: yIdx,
					},
					bottomLeft: coord{
						x: xIdx,
						y: yIdx + squareSize - 1,
					},
					bottomRight: coord{
						x: xIdx + squareSize - 1,
						y: yIdx + squareSize - 1,
					},
				}
				if debug > 1 {

					fmt.Printf("Potential Square: %v\n", square)
				}
				if square.topLeft.retrieveValue(input) == "#" &&
					square.topRight.retrieveValue(input) == "#" &&
					square.bottomLeft.retrieveValue(input) == "#" &&
					square.bottomRight.retrieveValue(input) == "#" {
					squares = append(squares, square)
				}
			}
		}
	}
	return squares
}

func main() {
	testFailures := 0
	for idx := range tests {
		input := prepInput(tests[idx].grid)
		squares := findSquares(input)
		if debug > 0 {
			fmt.Println("======== TEST SET ========")
			fmt.Printf("TEST BLOCK: %v\nARRAY: %v\nANSWER: %v\nFOUND ANSWER: %v\n", tests[idx].grid, input, tests[idx].squares, len(squares))
		}
		if tests[idx].squares != len(squares) {
			testFailures += 1
		}
	}

	if testFailures == 0 {
		input1, err := aocutils.GetInputParms("2026", "3")
		if err == nil {
			preppedInput1 := prepInput(input1)
			squares1 := findSquares(preppedInput1)
			fmt.Printf("ANSWER 1: %v\n", len(squares1))
		}
	}

}
