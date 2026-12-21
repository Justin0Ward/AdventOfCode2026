package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	lines := getInput(os.Args)
	instructions := map[string][]string{}
	pairs := [][]string{}

	for _, l := range lines {
		instruct := strings.Split(l, "-")
		startID := instruct[0]
		connIDsList := instruct[1]
		connectionIDs := strings.Split(connIDsList, ",")
		instructions[startID] = connectionIDs
	}

	for key := range instructions {
		for _, conn := range instructions[key] {
			pairs = append(pairs, []string{key, conn})
		}
	}

	allConnections := map[string][]string{}
	for i := range pairs {
		allConnections[pairs[i][0]] = append(allConnections[pairs[i][0]], pairs[i][1])
		allConnections[pairs[i][1]] = append(allConnections[pairs[i][1]], pairs[i][0])
	}

	highest := 0
	var highestKey string
	for k := range allConnections {
		current := len(allConnections[k])
		if current > highest {
			highest = current
			highestKey = k
		}
	}

	for k := range allConnections {
		fmt.Println(k, allConnections[k])
	}

	fmt.Println("most connections: ", highestKey)
}

func getInput(args []string) []string {
	filePath := "testinput"
	if len(args) > 1 {
		filePath = args[1]
	}
	input, _ := os.ReadFile(filePath + ".txt")
	lines := strings.Fields(string(input))
	return lines
}
