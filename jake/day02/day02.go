package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

// ================= GLOBALS =================

// Make a hard association between a
// specific rune and a specific index.
var runes = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

// Both ways.
var indicies = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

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
func processInput(fileInput []byte) ([]rune, error) {
	normalizedInput := []rune{}

	// For each line in the input file
	lines := strings.Split(string(fileInput), "\n")
	for _, line := range lines {

		// skip empty lines
		if line == "" {
			continue
		}

		// convert and append slice of runes to our normalized return value
		normalizedInput = slices.Concat(normalizedInput, []rune(line))
	}
	return normalizedInput, nil
}

// count how many of each rune we have
func getCounts(input []rune) map[rune]int {
	var counts = map[rune]int{
		'r': 0,
		'o': 0,
		'y': 0,
		'g': 0,
		'b': 0,
		'v': 0,
	}
	for _, char := range input {
		counts[char]++
	}
	return counts
}

// calculate the distance between the current index and the next index
func getDistance(currentIndex int, newIndex int) int {
	var distance int
	offset := newIndex - currentIndex
	if offset > 0 {
		distance = offset
	} else {
		distance = 6 + offset
	}
	return distance
}

// ================= PART 1 =================
func part1(input []rune) int {
	currentIndex := 0
	totalDistance := 0

	// for each rune in the input, calculate the distance between the
	// current index and the next index
	for _, char := range input {
		totalDistance += getDistance(currentIndex, indicies[char])
		currentIndex = indicies[char]
	}
	return totalDistance
}

// ================= PART 2 =================
func part2(input []rune) int {
	currentIndex := 0
	newIndex := 0
	totalDistance := 0

	// count each rune in the input string
	// to formulate the set of 'runes to be used'
	counts := getCounts(input)

	for x := 0; x < len(input); x++ {
		// if we've used all the runes for the current index,
		// then move backwards until we find an index that still
		// contains runes. (moving forwards would be the minimum distance)
		for y := 0; y < 6; y++ {
			newIndex = currentIndex - y
			if newIndex < 0 {
				newIndex += 6
			}
			if counts[runes[newIndex]] > 0 {
				break
			}
		}

		// once we've found an unused rune that gives us maximum
		// distance, add that distance to the total and then
		// decrement the count of that rune to indicate that it has
		// been 'used'
		totalDistance += getDistance(currentIndex, newIndex)
		counts[runes[newIndex]]--
		currentIndex = newIndex
	}
	return totalDistance
}
