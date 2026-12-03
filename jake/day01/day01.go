package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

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

	// count occurrences of each number in the input
	counts := getCounts(input)

	// get the answer for part 1
	part1Answer := part1(counts)
	fmt.Printf("Part 1 answer: %d\n", part1Answer)

	// get the answer for part 2
	part2Answer := part2(counts)
	fmt.Printf("Part 2 answer: %d\n", part2Answer)
}

// ================= HELPER FUNCTIONS =================

// procesInput takes the entire bytestring from the file
// and transforms it into a datastructure suitable for processing
func processInput(fileInput []byte) ([]int, error) {
	normalizedInput := []int{}

	// For each line in the input file
	lines := strings.Split(string(fileInput), "\n")
	for _, line := range lines {

		// skip empty lines
		if line == "" {
			continue
		}

		// convert the line to an integer
		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("error parsing line %q: %v", line, err)
		}
		normalizedInput = append(normalizedInput, num)
	}
	return normalizedInput, nil
}

// count how many times each number appears in the input
func getCounts(input []int) map[int]int {
	counts := map[int]int{}
	for _, num := range input {
		counts[num]++
		if _, ok := counts[num]; ok {
			counts[num]++
		} else {
			counts[num] = 1
		}
	}
	return counts
}

// ================= PART 1 =================
func part1(counts map[int]int) int {
	topThreeNums := []int{0, 0, 0}
	topThreeCounts := []int{0, 0, 0}
	for key, val := range counts {
		for index, _ := range slices.Backward(topThreeCounts) {
			if val > topThreeCounts[index] {
				tmpKey := topThreeNums[index]
				tmpVal := topThreeCounts[index]
				topThreeNums[index] = key
				topThreeCounts[index] = val
				key = tmpKey
				val = tmpVal
			}
		}
	}

	// multiply together the top 3, return the value
	return topThreeNums[0] * topThreeNums[1] * topThreeNums[2]
}

// ================= PART 2 =================
func part2(counts map[int]int) int {
	botThreeNums := []int{100000, 100000, 100000}
	botThreeCounts := []int{100000, 100000, 100000}
	for key, val := range counts {
		for index, _ := range slices.Backward(botThreeCounts) {
			if val < botThreeCounts[index] {
				tmpKey := botThreeNums[index]
				tmpVal := botThreeCounts[index]
				botThreeNums[index] = key
				botThreeCounts[index] = val
				key = tmpKey
				val = tmpVal
			}
		}
	}

	// multiply together the bottom 3, return the value
	return botThreeNums[0] * botThreeNums[1] * botThreeNums[2]
}
