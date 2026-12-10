package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	data := getInput(os.Args)
	for _, d := range data {
		fmt.Println(d)
	}
}

func getInput(args []string) []string {
	filePath := "testinput"
	if len(args) > 1 {
		filePath = args[1]
	}
	data, _ := os.ReadFile(filePath + ".txt")
	splitData := strings.Fields(string(data))
	return splitData
}
