package main

import (
	"os"
	"fmt"
)

func main() {
	day := "2"
	path, _ := os.Getwd()
	rawInput, err := os.ReadFile(path + "/inputs/inputFiles/day" + day + ".txt")
	if err != nil {
		fmt.Println(err)
	}

	part1 := part1(string(rawInput))

	fmt.Println("Part 1: ", part1)
	//fmt.Println("Part 2: ", part2)
}


func part1(input string) string {

	return ""
}
