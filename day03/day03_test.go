package main

import (
	"testing"
)

func TestDay02_1(t *testing.T) {
	tests := []struct {
		input string
		want int
	}{
		{  "#...#\n.....\n.....\n.....\n#...#", 1},

		{  "#.###\n.##.#\n##.##\n.#.#.\n.##.#", 1},

		{  ".#..#\n.....\n.....\n.#..#\n.....", 1},
			
		{  "#..#\n.##.\n.##.\n#..#", 2},

		{  "#.#.#\n.....\n#.#.#\n.....\n#.#.#", 5},

		{  "#####\n#####\n#####\n#####\n#####", 30},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got :=part1(tt.input); got != tt.want {
				t.Errorf("Checked: %s; want: %d, got: %d", tt.input, tt.want, got)
			}
		})
	}
}


func TestDay02_2(t *testing.T) {
	tests := []struct {
		input string
		want int
	}{
		//{  "\n.#...\n....#\n.....\n#....\n...#.", 1},

		{  "\n..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..", 6},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got :=part2(tt.input); got != tt.want {
				t.Errorf("Checked: %s; want: %d, got: %d", tt.input, tt.want, got)
			}
		})
	}
}
