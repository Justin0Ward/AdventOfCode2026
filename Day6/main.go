package main

import (
	"fmt"
	"os"
	"strings"
)

type instruction struct {
	startID       string
	connectionIDs []string
}

func main() {
	lines := getInput(os.Args)
	instructions := []instruction{}

	for _, v := range lines {
		instr := parseInstructions(v)
		instructions = append(instructions, instr)
	}

	fmt.Println(instructions)
}

func parseInstructions(s string) instruction {
	line := strings.Split(s, "-")
	start := line[0]
	touching := line[1]
	touchingSlice := strings.Split(touching, ",")
	return instruction{start, touchingSlice}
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
