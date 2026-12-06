package main

import (
	"os"
	"strings"
	"fmt"
)

func main() {
	day := "3"
	path, _ := os.Getwd()
	rawInput, err := os.ReadFile(path + "/input/inputFiles/day" + day + ".txt")
	if err != nil {
		fmt.Println(err)
	}

	answerOne := part1(string(rawInput))

	fmt.Println("Squares: ", answerOne)
}


func part1(input string) int {

	mapLines := strings.Split(strings.TrimSpace(input),"\n")

	squares := 0

	// Create the forest
	forest := [][]string{}
	for _, line := range mapLines {
		forest = append(forest, strings.Split(line, ""))
	}
	
	// Iterate over the rows of the forest
	for r, row := range forest[:len(forest)-1] {
		
		// Iterate over the spaces (except the last) in the row, ignore non-trees
		for s := range row[:len(row)-1] {
			if row[s] != "#" {
				continue
			}
			
			// If tree, find distance to next tree
			dist := 1
			for i := s + 1; i <  len(row); i++ {
				// If not a tree, increment distance, move on
				if row[i] != "#" {
					dist += 1
					continue
				}
				// If tree check the indexes [dist] away from the corners
				// Include a check to make sure corner + dist does not exceed the number of rows
				if r + dist >= len(forest) {
					break
				}
				if forest[r + dist][s] == "#" && forest[r + dist][i] == "#" {
					dist += 1
					squares += 1
					continue
				}
				dist +=1
			}
		}
	}
	return squares
}

func part1(input string) int {

	mapLines := strings.Split(strings.TrimSpace(input),"\n")

	squares := 0

	// Create the forest
	forest := [][]string{}
	for _, line := range mapLines {
		forest = append(forest, strings.Split(line, ""))
	}
	
	// Iterate over the rows of the forest
	for r, row := range forest[:len(forest)-1] {

		// iterate over the spaces (except last), ignore non-trees
		for s := range row[:len(row)-1] {
			if row[s] != "#" {
				continue
			}
			// Establish the x and y offsets
			xDist := 1
			yDist := 1
			
			// Search rows below, up to the distance our first tree is from the edge of the map
			for i := r + 1; i < s && i < len[forest]; i ++ {
				
				// Search spaces in each row up to the distance our first tree is from the bottom of the map
				for n := s + 1; n < (len(forest) - r) && n < len(forest[r]); n++ {

				}
			}
			

	}
}
