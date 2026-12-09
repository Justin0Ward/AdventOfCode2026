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
	// top left and top right corners of square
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
	sideLength := tl.x - tr.x
	bl := tl
	br := tr

	bl.y = tl.y + sideLength
	br.y = tl.y + sideLength

	if t.TreeAt(bl) && t.TreeAt(br) {
		return true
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
	p := pos.y*t.width + pos.x
	if tree {
		t.data[p] = '#'
	} else {
		t.data[p] = '.'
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
