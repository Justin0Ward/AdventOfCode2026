// Foggy Forest, Day 3,
// Advent of Code 2026
// - Justin Ward

package main

import (
	"fmt"
	"os"
	"strings"
)

type TreeMap struct {
	data   []byte
	width  int
	height int
}

type Vector2 struct {
	x int
	y int
}

func main() {
	trees, _ := getTreeMap(os.Args)

	fmt.Println(string(trees.data))

	fmt.Println(countSquares(trees))
}

func countSquares(t TreeMap) int {
	count := 0

	// top left and top right corners of square
	tl := Vector2{0, 0}

	for x := range t.width {
		for y := range t.height {
			tl.x = x
			tl.y = y
			if t.TreeAt(tl) {
				square := checkIfSquare(t, tl)
				if square {
					count++
				}
			}
		}
	}
	return count
}

func checkIfSquare(t TreeMap, startingTL Vector2) bool {
	tl := startingTL
	tr := tl

	if !t.TreeAt(tl) {
		return false
	}

	// find top right corner tree
	if tl.x < t.width-1 {
		for x := tl.x + 1; x < t.width; x++ {
			tr.x = x
			if t.TreeAt(tr) {
				break
			} else if x >= t.width {
				return false
			}
		}
	} else {
		// no more room for there to be a square
		return false
	}

	// bottom left and bottom right corners of square
	bl := tl
	br := tr

	for y := tl.y + 1; y < t.height; y++ {
		bl.y = y
		br.y = y

		if t.TreeAt(bl) && t.TreeAt(br) {
			//check if the side lengths are the same, for it to be a square
			if tl.x-tr.x == tl.y-bl.y {
				return true
			} else {
				return false
			}
		}
	}

	return false
}

func (t *TreeMap) TreeAt(pos Vector2) bool {
	if pos.x >= t.width || pos.x < 0 || pos.y >= t.height || pos.y < 0 {
		return false
	}
	return t.data[pos.y*t.width+pos.x] == '#'
}

func (t *TreeMap) SetTreeAt(pos Vector2, tree bool) {
	if tree {
		t.data[pos.y*t.width+pos.x] = '#'
	} else {
		t.data[pos.y*t.width+pos.x] = '.'
	}
}

func getTreeMap(args []string) (TreeMap, error) {
	filePath := "testinput"
	t := TreeMap{}

	if len(args) > 1 {
		filePath = args[1]
	}

	var err error
	t.data, err = os.ReadFile(filePath + ".txt")
	if err != nil {
		return TreeMap{}, err
	}

	for i, v := range t.data {
		if v == '\n' {
			t.width = i
			break
		}
	}

	//remove whitespace characters between lines
	s := strings.Join(strings.Fields(string(t.data)), "")
	t.data = []byte(s)

	t.height = len(t.data) / t.width

	return t, nil
}
