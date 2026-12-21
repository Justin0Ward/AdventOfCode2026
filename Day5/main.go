package main

import (
	"fmt"
	"os"
	"strconv"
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
	uniqueNums = map[string]int{}
)

func main() {
	buttons := getInput(os.Args)
	cmds := []cmd{}

	for _, bt := range buttons {
		cm := parseCmd(bt)
		cmds = append(cmds, cm)
		fmt.Println("0 ->", bt, "->", commands[cm.key]("0", cm.nums))
	}

	buttonsPressed := 0
	for i := range cmds {
		for j := range cmds {
			for k := range cmds {
				dis := "0"

				dis = commands[cmds[i].key](dis, cmds[i].nums)
				buttonsPressed++
				if dis == "0" {
					continue
				}

				dis = commands[cmds[j].key](dis, cmds[j].nums)
				buttonsPressed++
				if dis == "0" {
					continue
				}

				dis = commands[cmds[k].key](dis, cmds[k].nums)
				buttonsPressed++

				uniqueNums[dis]++
			}
		}
	}

	sum := 0
	for k := range uniqueNums {
		kVal, _ := strconv.Atoi(k)
		sum += kVal
	}

	fmt.Println(uniqueNums)
	fmt.Println("sum:", sum)
	// without the continues in the loop, before is 2187 presses, after the continues in the loop its 1179, same answer
	fmt.Println("button presses: ", buttonsPressed)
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
