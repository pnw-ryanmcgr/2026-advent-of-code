package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

// MAIN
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

	// count occurrences
	counts := getCounts(input)

	// get the answer for part 1
	part1Answer := part1(counts)
	fmt.Printf("Part 1 answer: %d\n", part1Answer)

	// get the answer for part 2
	part2Answer := part2(counts)
	fmt.Printf("Part 2 answer: %d\n", part2Answer)
}

// procesInput takes the entire bytestring from the file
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

// find the top 3 most common numbers, multiply them together
func part1(counts map[int]int) int {
	topThreeNums := []int{0, 0, 0}
	topThreeCounts := []int{0, 0, 0}
	for key, val := range counts {
		if val > topThreeCounts[2] {
			if val > topThreeCounts[1] {
				if val > topThreeCounts[0] {
					topThreeNums[2] = topThreeNums[1]
					topThreeNums[1] = topThreeNums[0]
					topThreeNums[0] = key
					topThreeCounts[2] = topThreeCounts[1]
					topThreeCounts[1] = topThreeCounts[0]
					topThreeCounts[0] = val
				} else {
					topThreeNums[2] = topThreeNums[1]
					topThreeNums[1] = key
					topThreeCounts[2] = topThreeCounts[1]
					topThreeCounts[1] = val
				}
			} else {
				topThreeNums[2] = key
				topThreeCounts[2] = val
			}
		}
	}

	// multiply together the top 3, return the value
	return topThreeNums[0] * topThreeNums[1] * topThreeNums[2]
}

// find the top 3 LEAST common numbers, multiply them together
func part2(counts map[int]int) int {
	botThreeNums := []int{100000, 100000, 100000}
	botThreeCounts := []int{100000, 100000, 100000}
	for key, val := range counts {
		if val < botThreeCounts[2] {
			if val < botThreeCounts[1] {
				if val < botThreeCounts[0] {
					botThreeNums[2] = botThreeNums[1]
					botThreeNums[1] = botThreeNums[0]
					botThreeNums[0] = key
					botThreeCounts[2] = botThreeCounts[1]
					botThreeCounts[1] = botThreeCounts[0]
					botThreeCounts[0] = val
				} else {
					botThreeNums[2] = botThreeNums[1]
					botThreeNums[1] = key
					botThreeCounts[2] = botThreeCounts[1]
					botThreeCounts[1] = val
				}
			} else {
				botThreeNums[2] = key
				botThreeCounts[2] = val
			}
		}
	}

	// multiply together the bottom 3, return the value
	return botThreeNums[0] * botThreeNums[1] * botThreeNums[2]
}
