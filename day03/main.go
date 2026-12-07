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

	squares := part1(string(rawInput))
	rotatedSquares := part2("\n.#...\n....#\n.....\n#....\n...#.")

	fmt.Println("Un-rotated squares: ", squares)
	fmt.Println("Rotated squares: ", rotatedSquares)
	fmt.Println("Total: ", squares + rotatedSquares)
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

func part2(input string) int {

	mapLines := strings.Split(strings.TrimSpace(input),"\n")

	squares := 0

	// Create the forest
	forest := [][]string{}
	for _, line := range mapLines {
		forest = append(forest, strings.Split(line, ""))
	}
	
	// Iterate over the rows of the forest
	for r, row := range forest[:len(forest)-2] {

		// Iterate over the spaces (except last), ignore non-trees
		for s := range row[:len(row)-1] {

			// If it's a tree, find all possible top corner trees
			if row[s] == "#" {
				fmt.Println("Tree at ", r, s)
			
				// Search rows below, up to the distance our first tree is from the edge of the map
				yOff := 1
				for y := r + 1; y <= len(row) - 1; y ++ {
					
					// Search spaces in each row up to the distance our first tree is from the bottom of the map
					xOff := 1
					for x := s + 1; x <= len(row) - 1; x++ {

						if (forest[y][x] == "#") {
							fmt.Println("2nd Corner at ", y, x)
							botCornerY := y + xOff 
							botCornerX := x - yOff
							lefCornerY := botCornerY - yOff
							lefCornerX := botCornerX - xOff
							fmt.Println("3 at: ", botCornerY, botCornerX)
							fmt.Println("4 at: ", lefCornerY, lefCornerX)
							if botCornerY < 0 || botCornerX < 0 || lefCornerY < 0 || lefCornerX < 0 {
								break
							}
							if forest[botCornerY][botCornerX] == "#" && forest[lefCornerY][lefCornerX] == "#" {
								fmt.Println("square found!")
								squares += 1
							}
						}
						xOff += 1
					}
					yOff += 1
				}
			}
		}	
	}
	return squares
}
