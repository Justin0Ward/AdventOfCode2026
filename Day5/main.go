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

type command func(string, []int) string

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
		cm := parseCmd(bt)
		fmt.Println(commands[cm.key]("0", cm.nums))
	}

	dis := "123"
	fmt.Println("dis:", dis)

	dis = commands["[bksp]"](dis, []int{})
	fmt.Println("dis:", dis)

	dis = commands["[bksp]"](dis, []int{})
	fmt.Println("dis:", dis)

	dis = commands["[bksp]"](dis, []int{})
	fmt.Println("dis:", dis)

	dis = commands["[bksp]"](dis, []int{})
	fmt.Println("dis:", dis)
}

// expects there to only be single digit numbers on the buttons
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
