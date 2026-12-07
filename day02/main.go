package main

import (
	"os"
	"strings"
	"fmt"
)

func main() {
	day := "2"
	path, _ := os.Getwd()
	rawInput, err := os.ReadFile(path + "/input/inputFiles/day" + day + ".txt")
	if err != nil {
		fmt.Println(err)
	}

//	part1 := part1(string(rawInput))
	part2 := part2(string(rawInput))

//	fmt.Println("Part 1: ", part1)
	fmt.Println("Part 2: ", part2)
}

func altPart1(input string) int {
	steps := strings.Split(input, "")

	track := "roygbv"

	points := strings.Split(track, "")
	
	firstStep := 0	
	
	total := firstStep
	for i := range steps[:len(steps)-1] {
		total += ((i + 1) - i + len(steps)) % len(steps)
	}

	return total
	
}




func part1(input string) int {

	// Input as chars
	steps := strings.Split(input, "")

	// Build a matrix of all possible 'starting points' and the distances to each other point
	// Matrix rows look like: "r": {"r": 6,"o": 1, "y": 2, "g": 3, "b": 4, "v": 5, },

	baseSteps := []string{"r", "o", "y", "g", "b", "v"}
	pointsMatrix := map[string]map[string]int{}
	
	// Build the matrix of values and their corresponding maps of distances
	for i, step := range baseSteps {
		pointsMatrix[step] = map[string]int{}
		start := i
		stepDistance := 6
		for _, s := range baseSteps[start:] {
			pointsMatrix[step][s] = stepDistance
			if stepDistance > 5 {
				stepDistance = 0
			}
			stepDistance ++
		}
		for _, s := range baseSteps[:start] {
			pointsMatrix[step][s] = stepDistance
			stepDistance ++
		}
	}

	// Calculate first step distance
	firstStep := pointsMatrix["r"][steps[0]]

	// Calculate the rest of the distances based on matrix values
	total := firstStep
	for i := range steps[:len(steps)-1] {
		current := steps[i]
		next := steps[i+1]
		total += pointsMatrix[current][next] 
	}

	return total
}


func part2(input string) int {

	// Input as chars
	steps := strings.Split(strings.TrimSpace(input), "")

	baseSteps := []string{"r", "o", "y", "g", "b", "v"}
	pointsMatrix := map[string]map[string]int{}
	
	// Build the matrix of values and their corresponding maps of distances
	for i, step := range baseSteps {
		pointsMatrix[step] = map[string]int{}
		start := i
		stepDistance := 6
		for _, s := range baseSteps[start:] {
			pointsMatrix[step][s] = stepDistance
			if stepDistance > 5 {
				stepDistance = 0
			}
			stepDistance ++
		}
		for _, s := range baseSteps[:start] {
			pointsMatrix[step][s] = stepDistance
			stepDistance ++
		}
	}
	
	// Optimal order of steps
	orderedSteps := []string{"r", "v", "b", "g", "y", "o"}

	// Map of points : number of times they appear in the input
	pointCounts := map[string]int{}
	for _, s := range steps {
		pointCounts[s] += 1
	}
	fmt.Println(pointCounts)
	
	// Go through the optimal step order and add step x count to the total
	total := 0
	prev := "r"
	for _, step := range orderedSteps {
		if _, ok := pointCounts[step]; !ok {
			continue
		}
		total += (pointsMatrix[prev][step])
		total += (pointCounts[step] - 1) * 6
		prev = step
	}
	return total
}
