package main

import (
	"fmt"
	"strconv"
	"strings"
	"slices"
	"cmp"
	"maps"
	"os"
	"log"
)

func main() {
	day := "1"
	path, _ := os.Getwd()
	rawInput, err := os.ReadFile(path + "/inputs/inputFiles/day" + day + ".txt")
	if err != nil {
		fmt.Println(err)
	}

	part1, part2 := part1And2(string(rawInput))

	fmt.Println("Part 1: ", part1)
	fmt.Println("Part 2: ", part2)
	
}

func part1And2(input string) (int, int) {

	// Separate the input items into a slice of strings
	cleanInput := strings.Fields(string(input))

	// Build a map of the codes and their respective counts
	codeMap := map[int]int{}

	for _, i := range cleanInput {
		i, err := strconv.Atoi(i)
		if err != nil {
			log.Fatal(err)
		}
		codeMap[i] += 1
	}

	// create an ordered slice of the codes (keys) based on values
	sorted := slices.SortedFunc(maps.Keys(codeMap), func(a, b int) int {
		return cmp.Compare(codeMap[b], codeMap[a])
	})

	// Multiply the top 3 most occurring codes together
	topThree := sorted[0] * sorted[1] * sorted[2]	
	
	// Multiply the bottom 3 most occurring codes together
	botThree := sorted[len(sorted)-1] * sorted[len(sorted)-2] * sorted[len(sorted)-3]

	return topThree, botThree 
}
