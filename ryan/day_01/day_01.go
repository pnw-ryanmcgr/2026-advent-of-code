package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	aocutils "github.com/Matt-Ivey/go-aoc-utils"
)

const debug = false

func sortAndAddByMode(inputs []string) (int, int) {
	counts := make(map[string]int)
	for i := range inputs {
		num := inputs[i]
		if num != "" {
			if debug {
				fmt.Println("======== DEBUG 2 ========")
				fmt.Println(num)
			}
			counts[num] += 1
		}
	}
	var sortedInputs []string
	for len(counts) > 0 {
		currMax := ""
		for x, y := range counts {
			if debug {
				fmt.Println("======== DEBUG 3 ========")
				fmt.Println(x)
				fmt.Println(y)
			}
			if currMax == "" || y > counts[currMax] {
				currMax = x
			}
		}
		if debug {
			fmt.Println("======== DEBUG 4 ========")
			fmt.Println(currMax)
		}
		sortedInputs = append(sortedInputs, currMax)
		delete(counts, currMax)
	}
	threeHighest := 1
	for _, val := range sortedInputs[:3] {
		i, _ := strconv.Atoi(val)
		threeHighest = threeHighest * i
	}
	threeLowest := 1
	for _, val := range sortedInputs[len(sortedInputs)-3:] {
		i, _ := strconv.Atoi(val)
		threeLowest = threeLowest * i
	}
	if debug {
		fmt.Println("======== DEBUG 5 ========")
		fmt.Println(threeHighest)
		fmt.Println(threeLowest)
	}
	return threeHighest, threeLowest
}

func prepInput(input string) []string {
	return strings.Split(input, "\n")
}

func main() {
	test_input, err := os.ReadFile("test_input")
	if err != nil {
		fmt.Println(err)
		return
	}
	preppedInput := prepInput(string(test_input))
	testX, testY := sortAndAddByMode(preppedInput)
	if testX == 186276 && testY == 193050 {
		input1, _ := aocutils.GetInputParms("2026", "1")
		preppedInput1 := prepInput(input1)
		fmt.Println(sortAndAddByMode(preppedInput1))
	}
}
