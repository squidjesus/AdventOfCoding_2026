package main

import (
	"fmt"
	"strconv"
	"strings"
	"slices"
	"cmp"
	"maps"
)

func day1_1() (int, int, error) {
	input, err := getInput(1)
	if err != nil {
		fmt.Println(err)
	}
cleanInput := strings.Fields(input)

	// build a map of the codes + counts
	numMap := map[string]int{}
	for _, i := range cleanInput {
		if err != nil {
			fmt.Println("Error converting to int: ", err)
		}
		numMap[i] += 1
	}

	// create an ordered slice of the codes (keys) based on values
	sorted := slices.SortedFunc(maps.Keys(numMap), func(a, b string) int {
		return cmp.Compare(numMap[b], numMap[a])
	})

	// Multiply the top 3 most occurring codes together
	topThreeMult, err := strconv.Atoi(sorted[0])
	if err != nil {
		return 0, 0, err
	}
	for _, code := range sorted[1:3] {
		next, err := strconv.Atoi(code)
		if err != nil {
			return 0, 0, err
		}
		topThreeMult = topThreeMult * next
	}
	
	// Multiply the bottom 3 most occurring codes together
	last := len(sorted)
	botThreeMult, err := strconv.Atoi(sorted[last-3])
	for _, code := range sorted[last-2:last] {
		next, err := strconv.Atoi(code)
		if err != nil {
			return 0, 0, err
		}
		botThreeMult = botThreeMult * next
	}

	return topThreeMult, botThreeMult, nil
}


