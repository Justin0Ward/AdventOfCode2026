package main

import "fmt"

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
	fmt.Println(countMoves(0, 'r'))
}

func countMoves(pos int, target byte) int {
	count := 0
	for target != wayPat[pos%len(wayPat)] || count == 0 {
		pos++
		count++
	}
	return count
}
