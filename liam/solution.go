/*

take input file
make []int
read each line

if !exist, create entry, value =1
if exist, value++

sort dict by value size

*/

package main

import (
	"bufio"
	"log"
	"os"
	"strconv"
)

// unsorted dictionary
var dict = map[int]int{}

func main() {
	input, err := os.ReadFile("input")
	if err != nil {
		log.Fatal(err)
	}

	scanner := bufio.NewScanner(input)

	for scanner.Scan() {
		dict[strconv.Atoi(scanner.Text())]++
	}

}
