package main

import (
	"fmt"
	"os"
)

const (
	pattern = "roygbv" // repeating waypoint pattern
)

func main() {
	fmt.Println(" - ", pattern, " - ")

	instructions := getInstructions(os.Args)
	solution := executeInstructions(instructions)

	fmt.Println("instructions:", string(instructions))
	fmt.Println("solution:", solution)

	fmt.Println(" - tests - ")

	fmt.Println("before:", string(instructions))
	maximizeInstructions(instructions)
	fmt.Println("after :", string(instructions))

	solution = executeInstructions(instructions)

	fmt.Println("solution:", solution)
}

func swapPos(sl []byte, pos, pos2 int) {
	sl[pos], sl[pos2] = sl[pos2], sl[pos]
}

func maximizeInstructions(instructions []byte) []byte {
	for pos, cur := range instructions {
		if pos+1 >= len(instructions) {
			break
		}

		// make first instruction an 'r' no matter what (because that gets us the furthest)
		if pos == 0 && cur != 'r' {
			s := pos + 1
			for s < len(instructions)-1 && instructions[s] != 'r' {
				s++
			}
			if 'r' == instructions[s] {
				swapPos(instructions, pos, s)
				pos = 0
				cur = instructions[pos]
			}
		}

		temp := cur
		for i := range 5 {
			found := false

			s := pos + 1
			for s < len(instructions)-1 && temp != instructions[s] {
				s++
			}
			if temp == instructions[s] {
				found = true
			}

			// if no more of the same character. look for the next longest.
			if found {
				swapPos(instructions, pos+1, s)
				break
			} else {
				temp = nextMostDistant(cur, i)
			}
		}
	}

	return instructions

	// continue down the slice until we land on another instance of what we are on.
	// insert it to just in front of our position
	// remove it from where it was found
	// check the next position
	// if there are no more that are what we are on, check the next most distant instruction.
	// find the next furthest instruct by looking at the key.
	// compare what is next distant with what the current pos is
}

func executeInstructions(instructions []byte) int {
	start := 0
	totalCount := 0
	for _, instruct := range instructions {
		totalCount += countMoves(start, instruct)
		start = instructToPosition(instruct)
	}
	return totalCount
}

func nextMostDistant(b byte, try int) byte {
	// find the furthest on the pattern from this byte.
	key := [6]byte{
		'r',
		'o',
		'y',
		'g',
		'b',
		'v',
	}
	return key[(instructToPosition(b)+(5-try))%len(key)]
}

func instructToPosition(b byte) int {
	key := map[byte]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	return key[b]
}

func countMoves(pos int, target byte) int {
	count := 0
	for target != pattern[pos%len(pattern)] || count == 0 {
		pos++
		count++
	}
	return count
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
