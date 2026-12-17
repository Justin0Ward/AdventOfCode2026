package main

import (
	"fmt"
	"os"
	"strings"
)

type cmd struct {
	key  string
	nums []int
}

type command func(int, []int) int

var (
	commands = map[string]command{
		"[]":     cmd_append,
		"[*]":    cmd_multiply,
		"[/]":    cmd_divide,
		"[->]":   cmd_replace,
		"[oct]":  cmd_octal,
		"[bksp]": cmd_backspace,
	}
)

func main() {
	buttons := getInput(os.Args)
	for _, bt := range buttons {
		c := parseCmd(bt)
		fmt.Println(c)
	}
	k := parseCmd(buttons[0])
	fmt.Println(commands[k.key](0, k.nums))
}

func parseCmd(button string) cmd {
	numbers := []int{}
	command := []byte{}

	for _, v := range []byte(button) {
		isDigit := v >= '0' && v <= '9'
		if isDigit {
			num := int(v - '0')
			numbers = append(numbers, num)
		} else {
			command = append(command, v)
		}
	}

	if len(numbers) == 0 {
		return cmd{string(command), numbers}
	}
	if len(numbers) == 1 {
		return cmd{string(command), numbers}
	}
	return cmd{string(command), numbers}
}

func getInput(args []string) []string {
	filePath := "puzzleinput"
	if len(args) > 1 {
		filePath = args[1]
	}
	input, _ := os.ReadFile(filePath + ".txt")
	buttons := strings.Fields(string(input))
	return buttons
}
