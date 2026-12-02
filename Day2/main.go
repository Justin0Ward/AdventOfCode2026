package main

import (
	"fmt"
	"os"
)

const (
	wayPat = "roygbv" // repeating waypoint pattern
)

func main() {
	fmt.Println(wayPat)

	instructions, _ := os.ReadFile("puzzleinput.txt")
	fmt.Println("puzzle:", executeInstructions(instructions))
}

func executeInstructions(instructions []byte) int {
	key := map[byte]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	start := 0
	totalCount := 0
	for _, instruct := range instructions {
		totalCount += countMoves(start, instruct)
		start = key[instruct]
	}
	return totalCount
}

func countMoves(pos int, target byte) int {
	count := 0
	for target != wayPat[pos%len(wayPat)] || count == 0 {
		pos++
		count++
	}
	return count
}
