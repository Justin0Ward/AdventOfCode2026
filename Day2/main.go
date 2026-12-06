package main

import (
	"fmt"
	"os"
)

const (
	pattern = "roygbv" // repeating waypoint pattern
)

var patternOrderKey = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() {
	fmt.Println(" - ", pattern, " - ")

	instructions := getInstructions(os.Args)

	fmt.Println("\nbefore:", string(instructions))

	maximizeInstructions(instructions)
	fmt.Println("\nafter :", string(instructions))

	solution := executeInstructions(instructions)

	fmt.Println("\nsolution:", solution)
}

// expects there to be at least one intruction of the first in the pattern
func maximizeInstructions(instructions []byte) []byte {
	for pos, cur := range instructions {
		if pos+1 >= len(instructions) {
			break
		}

		// first instruction should be first letter of pattern (expects
		// there to be at least 1 in the intructions)
		if pos == 0 && cur != pattern[0] {
			s := pos + 1
			for s < len(instructions)-1 && instructions[s] != pattern[0] {
				s++
			}
			if pattern[0] == instructions[s] {
				swapPos(instructions, pos, s)
				pos = 0
				cur = instructions[pos]
			} else {
				panic("no " + string(pattern[0]) + " in intructions.")
			}
		}

		// COULD-DO: Could add a way to check for the furthest based on the
		// furthest from the first of the pattern, instead of just what
		// the current instruction is.
		temp := cur
		// finds the next furthest instruction and put it next in line
		for i := range len(pattern) - 1 {
			found := false

			s := pos + 1
			for s < len(instructions)-1 && temp != instructions[s] {
				s++
			}
			if temp == instructions[s] {
				found = true
			}

			if found {
				swapPos(instructions, pos+1, s)
				break
			} else {
				temp = nextMostDistant(cur, i)
			}
		}
	}

	return instructions
}

func executeInstructions(instructions []byte) int {
	start := 0
	totalCount := 0
	for _, instruct := range instructions {
		totalCount += countMoves(start, instruct)
		start = patternOrderKey[instruct]
	}
	return totalCount
}

func nextMostDistant(b byte, try int) byte {
	// tries the next down the pattern, excluding the one it started on
	possible := len(pattern) - 1 - try
	return pattern[(patternOrderKey[b]+possible)%len(pattern)]
}

func countMoves(pos int, target byte) int {
	count := 0
	for target != pattern[pos%len(pattern)] || count == 0 {
		pos++
		count++
	}
	return count
}

func swapPos(sl []byte, pos, pos2 int) {
	sl[pos], sl[pos2] = sl[pos2], sl[pos]
}

func getInstructions(args []string) []byte {
	var filePath string = "testinput1"
	if len(args) > 1 {
		filePath = args[1]
	}
	instructions, err := os.ReadFile(filePath + ".txt")
	if err != nil {
		panic(err)
	}
	return instructions
}
