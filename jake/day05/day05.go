package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

// ================= GLOBALS =================
// OpType identifies one kind of microwave button.
type OpType int

const (
	OpSimple   OpType = iota // [A]: append digit A to the display.
	OpMultiply               // [*A]: multiply the display by A.
	OpDivide                 // [/A]: divide the display by A, rounded down.
	OpReplace                // [A->B]: replace each digit A with B.
	OpOctal                  // [oct]: show the display in octal.
	OpBksp                   // [bksp]: remove the rightmost digit.
)

// ================= STRUCTS & METHODS =================

// op is one parsed button. Only OpReplace uses secondOp.
type op struct {
	opType   OpType // The kind of button.
	firstOp  int    // A in the button label, if present.
	secondOp int    // B in the button label, if present.
}

// Operate applies the button to display and returns the new value.
// It returns an error if the result does not parse as an integer,
// or if the button type is unknown.
func (o op) Operate(display int) (int, error) {
	switch o.opType {
	case OpSimple:
		if display == 0 {
			return o.firstOp, nil
		} else {
			// Join the two numbers as text.
			catVal := strconv.Itoa(display) + strconv.Itoa(o.firstOp)
			retVal, err := strconv.Atoi(catVal)
			if err != nil {
				return 0, fmt.Errorf("error parsing %q: %v", catVal, err)
			}
			return retVal, nil
		}
	case OpMultiply:
		return display * o.firstOp, nil
	case OpDivide:
		return display / o.firstOp, nil
	case OpReplace:
		strDisplay := []rune(strconv.Itoa(display))
		strFirstOp := strconv.Itoa(o.firstOp)
		strSecOp := strconv.Itoa(o.secondOp)
		// Replace each digit that is equal to firstOp with secondOp.
		for idx, char := range strDisplay {
			if strFirstOp == string(char) {
				strDisplay[idx] = []rune(strSecOp)[0]
			}
		}
		retVal, err := strconv.Atoi(string(strDisplay))
		if err != nil {
			return 0, fmt.Errorf("error parsing %q: %v", strDisplay, err)
		}
		return retVal, nil
	case OpOctal:
		// Write the value in octal, then read the digits as decimal.
		octal := strconv.FormatInt(int64(display), 8)
		retVal, err := strconv.Atoi(octal)
		if err != nil {
			return 0, fmt.Errorf("error parsing %q: %v", octal, err)
		}
		return retVal, nil
	case OpBksp:
		strDisplay := []rune(strconv.Itoa(display))
		// Remove the last digit. An empty display becomes 0.
		newDisplay := strDisplay[:len(strDisplay)-1]
		if len(newDisplay) < 1 {
			newDisplay = []rune{'0'}
		}
		retVal, err := strconv.Atoi(string(newDisplay))
		if err != nil {
			return 0, fmt.Errorf("error parsing %q: %v", newDisplay, err)
		}
		return retVal, nil
	}
	return 0, fmt.Errorf("no valid operation detected")
}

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

	// get the answer for part 2 test input
	part2TestAnswer, err := part2(testInput)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Part 2 test answer: %d\n", part2TestAnswer)

	// get the answer for part 2
	part2Answer, err := part2(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Part 2 answer: %d\n", part2Answer)
}

// ================= HELPER FUNCTIONS =================

// processInput parses each button label in the file into an op.
func processInput(fileInput []byte) ([]op, error) {
	var input = []op{}
	var err error
	//operations := []string{}

	// For each line in the input file
	lines := strings.Split(string(fileInput), "\n")
	for _, line := range lines {

		// skip empty lines
		if line == "" {
			continue
		}
		operations := strings.Fields(line)

		for _, operation := range operations {
			var newOp = op{}
			// Remove the square brackets.
			strippedOp := operation[1 : len(operation)-1]
			// Identify the button by its text. All operands are one digit.
			if strippedOp == "bksp" {
				newOp.opType = OpBksp
			} else if strippedOp == "oct" {
				newOp.opType = OpOctal
			} else if strippedOp[0] == '*' {
				newOp.opType = OpMultiply
				newOp.firstOp, err = strconv.Atoi(string(strippedOp[1]))
				if err != nil {
					return nil, fmt.Errorf("error parsing operation %q: %v", operation, err)
				}
			} else if strippedOp[0] == '/' {
				newOp.opType = OpDivide
				newOp.firstOp, err = strconv.Atoi(string(strippedOp[1]))
				if err != nil {
					return nil, fmt.Errorf("error parsing operation %q: %v", operation, err)
				}
			} else if len(strippedOp) == 4 {
				// Four characters is the A->B button.
				newOp.opType = OpReplace
				newOp.firstOp, err = strconv.Atoi(string(strippedOp[0]))
				if err != nil {
					return nil, fmt.Errorf("error parsing operation %q: %v", operation, err)
				}
				newOp.secondOp, err = strconv.Atoi(string(strippedOp[3]))
				if err != nil {
					return nil, fmt.Errorf("error parsing operation %q: %v", operation, err)
				}
			} else {
				newOp.opType = OpSimple
				newOp.firstOp, err = strconv.Atoi(string(strippedOp[0]))
				if err != nil {
					return nil, fmt.Errorf("error parsing operation %q: %v", operation, err)
				}
			}

			input = append(input, newOp)
		}

	}
	return input, nil
}

// getAllPossibleCombos returns each sequence of one to three button indexes.
func getAllPossibleCombos(length int) [][]int {
	combos := [][]int{}
	for i := 0; i < length; i++ {
		combos = append(combos, []int{i})
		for j := 0; j < length; j++ {
			combos = append(combos, []int{i, j})
			for k := 0; k < length; k++ {
				combos = append(combos, []int{i, j, k})
			}
		}
	}
	return combos
}

// evalCombo presses the buttons at the given indexes in order, from a display of 0.
func evalCombo(input []op, combo []int) (int, error) {
	var display = 0
	var err error
	for _, val := range combo {
		display, err = input[val].Operate(display)
		if err != nil {
			return 0, fmt.Errorf("error operating on display %q with operator %q: %v", display, input[val], err)
		}
	}
	return display, nil
}

// evalAllCombos collects each display value that the buttons can reach from display.
func evalAllCombos(input []op, display int, displays []int) ([]int, error) {
	var err error
	var result int
	for _, operation := range input {
		result, err = operation.Operate(display)
		if err != nil {
			return nil, fmt.Errorf("error operating on display %q with operator %q: %v", display, operation, err)
		}
		displayStr := strconv.Itoa(result)
		// Ignore values with more than four digits.
		if len(displayStr) > 4 {
			continue
		}
		// Explore each new value only once.
		if !slices.Contains(displays, result) {
			displays = append(displays, result)
			displays, err = evalAllCombos(input, result, displays)
			if err != nil {
				return nil, fmt.Errorf("error operating on display %q with operator %q: %v", display, operation, err)
			}
		}
	}
	return displays, nil
}

// ================= PART 1 =================

// part1 sums each distinct value reachable in at most three button presses.
func part1(input []op) (int, error) {
	combos := getAllPossibleCombos(len(input))
	resultSlice := []int{}
	retVal := 0
	for _, combo := range combos {
		result, err := evalCombo(input, combo)
		if err != nil {
			return 0, fmt.Errorf("error evaluating combo %q: %v", combo, err)
		}
		// Count each distinct value once.
		if !slices.Contains(resultSlice, result) {
			resultSlice = append(resultSlice, result)
			retVal += result
		}

	}
	return retVal, nil
}

// ================= PART 2 =================

// part2 sums each distinct value reachable with any number of button presses.
func part2(input []op) (int, error) {
	displays, err := evalAllCombos(input, 0, []int{})
	retVal := 0
	if err != nil {
		return 0, fmt.Errorf("error evaluating all combos: %v", err)
	}
	for _, display := range displays {
		retVal += display
	}
	return retVal, nil
}
