package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const filepath string = "input.txt"

var dial int = 50
var dial_count int

var left int
var right int

func main() {

	fmt.Println("Starting!")

	file, err := os.Open(filepath)
	if err != nil {
		fmt.Println("Error: input.txt not found.")
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		var number int
		var numbers string

		if strings.Contains(line, "L") {
			left++

			_, numbers, _ = strings.Cut(line, "L")
			number, _ = strconv.Atoi(numbers)

			dial = dial - number
			for dial < 0 {
				dial = dial + 100
			}
		}
		if strings.Contains(line, "R") {
			right++

			_, numbers, _ = strings.Cut(line, "R")
			number, _ = strconv.Atoi(numbers)

			dial = dial + number
			for dial >= 100 {
				dial = dial - 100
			}
		}

		if dial == 0 {
			dial_count++
		}

	}
	fmt.Println("Left", left, "Right", right)
	fmt.Println(dial_count)

}
