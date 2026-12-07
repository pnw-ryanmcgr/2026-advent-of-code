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

var test1 = []test{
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

var test2 = []test{
	{squares: 1, grid: `
#...#
.....
.....
.....
#...#`},

	{squares: 1, grid: `
.#...
....#
.....
#....
...#.`},

	{squares: 1, grid: `
..#..
.....
#...#
.....
..#..`},

	{squares: 1, grid: `
....#..
.......
#......
.......
......#
.......
..#....`},

	{squares: 6, grid: `
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`},

	{squares: 6, grid: `
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`},

	{squares: 5, grid: `
#.###
.##.#
##.##
.#.#.
.##.#`},

	{squares: 196, grid: `
#######
#######
#######
#######
#######
#######
#######`},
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

func findSquares(input [][]string, rotation bool) []square {
	var maxSquareSize, rotationMulti int
	var squares []square
	if len(input) < len(input[0]) {
		maxSquareSize = len(input) + 1
	} else {
		maxSquareSize = len(input[0]) + 1
	}
	if rotation {
		rotationMulti = 1
	}
	for squareSize := 2; squareSize < maxSquareSize; squareSize++ {
		for yIdx := 0; yIdx < len(input)-squareSize+1; yIdx++ {
			for xIdx := 0; xIdx < len(input[yIdx])-squareSize+1; xIdx++ {
				roto := 0
				for {
					if debug > 1 {

						fmt.Printf("== Roto: %v\n", roto)
					}
					square := square{
						topLeft: coord{
							x: xIdx + roto,
							y: yIdx,
						},
						topRight: coord{
							x: xIdx + squareSize - 1,
							y: yIdx + roto,
						},
						bottomLeft: coord{
							x: xIdx,
							y: yIdx + squareSize - 1 - roto,
						},
						bottomRight: coord{
							x: xIdx + squareSize - 1 - roto,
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
					// -3
					// 1 for over rotation
					// 1 for initial state
					// 1 for the final state exit aka do while
					if roto > squareSize*rotationMulti-3 {
						break
					} else {
						roto++
					}
				}
			}
		}
	}
	return squares
}

func main() {
	testFailures := 0
	for idx := range test1 {
		input := prepInput(test1[idx].grid)
		squares := findSquares(input, false)
		if debug > 0 {
			fmt.Println("======== TEST SET ========")
			fmt.Printf("TEST BLOCK: %v\nARRAY: %v\nANSWER: %v\nFOUND ANSWER: %v\n", test1[idx].grid, input, test1[idx].squares, len(squares))
		}
		if test1[idx].squares != len(squares) {
			testFailures += 1
		}
	}
	for idx := range test2 {
		input := prepInput(test2[idx].grid)
		squares := findSquares(input, true)
		if debug > 0 {
			fmt.Println("======== TEST SET ========")
			fmt.Printf("TEST BLOCK: %v\nARRAY: %v\nANSWER: %v\nFOUND ANSWER: %v\n", test2[idx].grid, input, test2[idx].squares, len(squares))
		}
		if test2[idx].squares != len(squares) {
			testFailures += 1
		}
	}

	if testFailures == 0 {
		input, err := aocutils.GetInputParms("2026", "3")
		if err == nil {
			preppedInput := prepInput(input)
			squares1 := findSquares(preppedInput, false)
			fmt.Printf("ANSWER 1: %v\n", len(squares1))
			squares2 := findSquares(preppedInput, true)
			fmt.Printf("ANSWER 2: %v\n", len(squares2))
		}
	}
}
