package main

import (
	"fmt"
	aocutils "github.com/Matt-Ivey/go-aoc-utils"
	"slices"
	"strings"
)

const debug = false

var roygbv = [...]string{"r", "o", "y", "g", "b", "v"}

func optimizeWaypointPattern(pattern string) string {
	numChar := map[string]int{
		"r": 0,
		"o": 0,
		"y": 0,
		"g": 0,
		"b": 0,
		"v": 0,
	}
	if debug {
		fmt.Println("======== DEBUG 3 ========")
		fmt.Printf("ORIGINAL PATTERN: %v\n", pattern)
	}
	waypoints := strings.Split(pattern, "")
	for next := range waypoints {
		numChar[waypoints[next]] += 1
	}
	newPattern :=
		strings.Repeat("r", numChar["r"]) +
			strings.Repeat("v", numChar["v"]) +
			strings.Repeat("b", numChar["b"]) +
			strings.Repeat("g", numChar["g"]) +
			strings.Repeat("y", numChar["y"]) +
			strings.Repeat("o", numChar["o"])

	if debug {
		fmt.Printf("NEW PATTERN:      %v\n", newPattern)
	}
	return newPattern
}

func getWaypointPattern(pattern string) int {
	total := 0
	waypoints := strings.Split(pattern, "")
	for next := range waypoints {
		if debug {
			fmt.Println("======== DEBUG 1 ========")
			fmt.Printf("CURRENT TOTAL: %v, NEXT WAYPOINT: %v\n", total, waypoints[next])
		}
		if slices.Contains(roygbv[:], waypoints[next]) {
			for {
				total += 1
				idx := total % 6
				if waypoints[next] == roygbv[idx] {
					if debug {
						fmt.Println("======== DEBUG 2 ========")
						fmt.Printf("TOTAL: %v, WAYPOINT FOUND: %v\n", total, waypoints[next])
					}
					break
				}
			}
		}
	}
	return total
}

func main() {
	testSet1 := map[string]int{
		"roygbv": 11,
		"vbgyor": 30,
		"vvvvvv": 35,
	}
	testSet2 := map[string]int{
		"vrvbvg":             33,
		"groovyyoyo":         55,
		"roygbvroygbvroygbv": 103,
	}
	testSuccess := 0
	for test, ans := range testSet1 {
		if debug {
			fmt.Println("======== TEST SET ========")
			fmt.Printf("TEST LINE: %v, ANSWER; %v\n", test, ans)
		}
		if getWaypointPattern(test) != ans {
			testSuccess += 1
			fmt.Println("Test failed.")
		} else if debug {
			fmt.Println("Test success.")
		}
	}
	for test, ans := range testSet2 {
		if debug {
			fmt.Println("======== TEST SET ========")
			fmt.Printf("TEST LINE: %v, ANSWER; %v\n", test, ans)
		}
		if getWaypointPattern(optimizeWaypointPattern(test)) != ans {
			testSuccess += 1
			fmt.Println("Test failed.")
		} else if debug {
			fmt.Println("Test success.")
		}
	}
	if testSuccess == 0 {
		input1, _ := aocutils.GetInputParms("2026", "2")
		fmt.Printf("ANSWER 1: %v\n", getWaypointPattern(input1))
		fmt.Printf("ANSWER 2: %v\n", getWaypointPattern(optimizeWaypointPattern(input1)))
	}
}
