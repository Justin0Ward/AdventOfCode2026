// Foggy Forest, Day 3,
// Advent of Code 2026
// - Justin Ward

package main

import (
	"fmt"
	"os"
)

type TreeMap struct {
	data   []byte
	width  int
	height int
}

func main() {
	trees, _ := getTreeMap(os.Args)

	fmt.Println(string(trees.data))
}

func getTreeMap(args []string) (TreeMap, error) {
	filePath := "testinput"
	trees := TreeMap{}

	if len(args) > 1 {
		filePath = args[1]
	}

	var err error
	trees.data, err = os.ReadFile(filePath + ".txt")
	if err != nil {
		return TreeMap{}, err
	}

	for i, v := range trees.data {
		if v == '\n' {
			trees.width = i
			break
		}
	}
	trees.height = len(trees.data) / trees.width

	return trees, nil
}
