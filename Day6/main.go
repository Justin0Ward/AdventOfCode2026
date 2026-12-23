// Advent of Code Day 6, Obscured Aviation
// Justin Ward

// Given "instructions" for a tangle of christmas lights, figure the orthaganol
// connections of each light. Then figure which light is in the center.

// THE KEY IDEA I HAD TO DISCOVER/LEARN: Graph data strutures

package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	lines := getInput(os.Args)
	instructions := map[string][]string{}

	// Parse the connections from the input
	for _, l := range lines {
		instruct := strings.Split(l, "-")
		startID := instruct[0]
		connIDsList := instruct[1]
		connectionIDs := strings.Split(connIDsList, ",")
		instructions[startID] = connectionIDs
	}

	// Count each pair of unique connections
	pairs := [][]string{}
	for key := range instructions {
		for _, conn := range instructions[key] {
			pairs = append(pairs, []string{key, conn})
		}
	}

	// Add to a map of each unique light ID to get all connections of each light
	allConn := map[string][]string{}
	for _, p := range pairs {
		first := p[0]
		second := p[1]
		if !slices.Contains(allConn[first], second) {
			allConn[first] = append(allConn[first], second)
		}
		if !slices.Contains(allConn[second], first) {
			allConn[second] = append(allConn[second], first)
		}
	}

	// allConn now is a Adjacency List Representation of a Graph data structure
	fmt.Println(allConn)

	fmt.Println("center:", findCenter(allConn))
}

func findCenter(m map[string][]string) string {
	if len(m) <= 1 {
		for k := range m {
			return k
		}
	} else {
		longest := 0
		for _, v := range m {
			if len(v) > longest {
				longest = len(v)
			}
		}
		toDels := []string{}
		for node, conn := range m {
			if len(conn) < longest {
				toDels = append(toDels, node)
			}
		}
		if len(m) > 1 {
			for _, d := range toDels {
				delVertex(m, d)
			}
		}
	}

	return findCenter(m)
}

// In a Adjacency List Representation of a Graph, delete a vertex
func delVertex(graph map[string][]string, toDel string) {
	// delete the node in the graph
	delete(graph, toDel)

	// delete all the connections of that node in the rest of the graph
	for k := range graph {
		for i, v2 := range graph[k] {
			if v2 == toDel {
				graph[k] = slices.Delete(graph[k], i, i+1)
			}
		}
	}
}

func getInput(args []string) []string {
	filePath := "testinput2"
	if len(args) > 1 {
		filePath = args[1]
	}
	input, _ := os.ReadFile(filePath + ".txt")
	lines := strings.Fields(string(input))
	return lines
}
