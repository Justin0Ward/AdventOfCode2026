package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	dataLines := getData()

	ids := countUniqueIds(dataLines)
	topThree := findTopThree(ids)
	puzzleAnswer := getProductOfIDs(topThree)

	fmt.Println(topThree)
	fmt.Println(puzzleAnswer)
}

// small loop to multiply 3 numbers together
func getProductOfIDs(topThree [3]string) int {
	sum := 1
	for _, v := range topThree {
		num, _ := strconv.Atoi(v)
		sum *= num
	}
	return sum
}

// Given a map of numbers as strings paired with their counts,
// find the top three most common strings.
func findTopThree(ids map[string]int) [3]string {
	type kv struct {
		Key   string
		Value int
	}

	var pairs []kv
	for k, v := range ids {
		pairs = append(pairs, kv{k, v})
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].Value > pairs[j].Value
	})

	var topThree [3]string
	for i := range len(topThree) {
		topThree[i] = pairs[i].Key
	}

	return topThree
}

// Use map to limit to unique ids, loop through and count each time it comes up
func countUniqueIds(idLines []string) map[string]int {
	ids := make(map[string]int)
	for _, l := range idLines {
		ids[l]++
	}
	return ids
}

// Get args from user for the file to open, or just use the default
// test file. and return it as an slice of strings.
func getData() []string {
	var file string
	if len(os.Args) > 1 {
		file = os.Args[1]
	} else {
		file = "testinput.txt"
	}

	fileData, err := os.ReadFile(file)
	if err != nil {
		fmt.Println("error reading file")
		panic(err)
	}

	return strings.Fields(string(fileData))
}
