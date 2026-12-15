package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	data, selected := getInput(os.Args)
	for _, d := range data {
		fmt.Println(d)
	}
	fmt.Println()

	instructions := findPrinterInstructions(data[selected])

	fmt.Println("data:\t\t", data[selected])
	fmt.Println("instruct:\t", instructions)
	fmt.Println("\t\t", barcodePrinter(instructions, len(data[selected])))
}

func barcodePrinter(instructions string, length int) string {
	newBarcode := make([]byte, length)

	for i := range length {
		newBarcode[i] = instructions[i%len(instructions)]
	}

	return string(newBarcode)
}

func findPrinterInstructions(damagedCode string) string {
	possible := ""

	for _, v := range damagedCode {
		if v != '?' {
			possible = possible + string(v)
		}
	}
	return possible
}

func getInput(args []string) ([]string, int) {
	filePath := "testinput"
	instructionSelection := 0
	if len(args) > 1 {
		filePath = args[1]
	}
	if len(args) > 2 {
		instructionSelection, _ = strconv.Atoi(args[2])
	}
	data, _ := os.ReadFile(filePath + ".txt")
	splitData := strings.Fields(string(data))
	return splitData, instructionSelection
}
