package main

import (
	"fmt"
	"os"
	"strconv"
)

const (
	wayPat = "roygbv" // repeating waypoint pattern

	test1   = "roygbv"
	answer1 = 11
	test2   = "vbgyor"
	answer2 = 30
	test3   = "vvvvvv"
	answer3 = 35
)

func main() {
	fmt.Println(wayPat)

	userStart, userChar := getInputInstructions()
	fmt.Println("user input:", userStart, string(userChar[0]))
	fmt.Println("moved: ", countMoves(userStart, userChar[0]))

	fmt.Println("test1:", executeInstructions(test1))
	fmt.Println("test2:", executeInstructions(test2))
	fmt.Println("test3:", executeInstructions(test3))

	instructions, _ := os.ReadFile("puzzleinput.txt")
	fmt.Println("puzzle:", executeInstructions(string(instructions)))
}

func executeInstructions(instructions string) int {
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
		totalCount += countMoves(start, byte(instruct))
		start = key[byte(instruct)]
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

func getInputInstructions() (int, string) {
	var startPos int
	var endChar string
	if len(os.Args) > 1 {
		startPos, _ = strconv.Atoi(os.Args[1])
		endChar = os.Args[2]
	} else {
		startPos = 0
		endChar = "r"
	}
	return startPos, endChar
}
