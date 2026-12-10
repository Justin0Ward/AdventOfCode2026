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

// checks every single potential top right corner and sees if there
// are any squares formed with it. Even multiple from the same top
// right corner. Every single position of the same row it checks the
// size of a side downward to check for squares.
func countSquares(t TreeMap) int {
	count := 0
	tlCornersToCheck := []Vector2{}

	// top left corners of squares
	corner := Vector2{0, 0}

	// scan entire string for all potential top left corners of a square
	for x := 0; x < t.width-1; x++ {
		for y := 0; y < t.height-1; y++ {
			corner.x = x
			corner.y = y
			if t.TreeAt(corner) {
				tlCornersToCheck = append(tlCornersToCheck, corner)
			}
		}
	}

	// check all found potential top left corners
	for _, tl := range tlCornersToCheck {
		tr := tl

		trCornersToCheck := []Vector2{}

		if !t.TreeAt(tl) {
			continue
		}

		// find top right corner tree
		if tl.x < t.width-1 {
			for x := tl.x + 1; x < t.width; x++ {
				tr.x = x
				if t.TreeAt(tr) {
					trCornersToCheck = append(trCornersToCheck, tr)
				}
			}
		} else {
			// row has no top right corner for a square
			continue
		}

		// try the potential top right corners to try. Maybe multiple per line
		for _, trc := range trCornersToCheck {
			// bottom left and bottom right corners of square
			sideLength := trc.x - tl.x
			bl := tl
			br := trc

			bl.y = tl.y + sideLength
			br.y = tl.y + sideLength

			if t.TreeAt(bl) && t.TreeAt(br) {
				count++
			}
		}
	}

	return count
}

func (t *TreeMap) TreeAt(pos Vector2) bool {
	if pos.x >= t.width || pos.x < 0 || pos.y >= t.height || pos.y < 0 {
		return false
	}
	return t.data[pos.y*t.width+pos.x] == '#'
}

func (t *TreeMap) SetTreeAt(pos Vector2, tree bool) {
	if pos.x >= t.width || pos.x < 0 || pos.y >= t.height || pos.y < 0 {
		return
	}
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
