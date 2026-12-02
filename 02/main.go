package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

func readInput(fname string) string {
	content, err := os.ReadFile(fname)
	if err != nil {
		log.Fatal(err)
	}

	// Convert []byte to string
	return string(content)
}

func main() {
	args := os.Args
	if len(args) < 2 {
		fmt.Printf("Enter input file name.\n")
		return
	}
	params := os.Args[1]
	inputName := strings.Split(params, " ")[0]
	text := readInput(inputName)
	start := time.Now()
	result := run(text)
	end := time.Now()
	fmt.Printf("Result: %v\n", result)
	fmt.Printf("Running time: %v\n", end.Sub(start))
	start = time.Now()
	result = run2(text)
	end = time.Now()
	fmt.Printf("Result 2: %v\n", result)
	fmt.Printf("Running time: %v\n", end.Sub(start))
}

func run(input string) string {
	// map "roygbv" to "012345"
	cmap := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	cursor := 0
	totalDistance := 0
	for _, c := range input {
		distance := (cmap[c] - cursor + 6) % 6
		if distance == 0 {
			distance = 6
		}
		totalDistance += distance
		cursor = cmap[c]
	}
	return fmt.Sprintf("%d", totalDistance)
}

func run2(input string) string {
	// map "roygbv" to "012345"
	colors := []rune{'r', 'v', 'b', 'g', 'y', 'o'}
	cmap := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	cursor := 0
	totalDistance := 0
	// count how many of each color we have
	colorCount := make(map[rune]int)
	for _, c := range input {
		colorCount[c]++
	}
	rearrangedInput := make([]rune, 0, len(input))
	for aRune := range colors {
		color := colors[aRune]
		for i := 0; i < colorCount[color]; i++ {
			rearrangedInput = append(rearrangedInput, color)
		}
	}
	for _, c := range rearrangedInput {
		distance := (cmap[c] - cursor + 6) % 6
		if distance == 0 {
			distance = 6
		}
		totalDistance += distance
		cursor = cmap[c]
	}
	return fmt.Sprintf("%d", totalDistance)
}
