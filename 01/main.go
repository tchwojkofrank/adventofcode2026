package main

import (
	"fmt"
	"log"
	"os"
	"slices"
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
	lines := strings.Split(input, "\n")
	values := make([]int, len(lines))
	for i, line := range lines {
		fmt.Sscanf(line, "%d", &values[i])
	}
	valueMap := make(map[int]int)
	for _, value := range values {
		valueMap[value]++
	}
	keys := make([]int, 0, len(valueMap))
	for key := range valueMap {
		keys = append(keys, key)
	}
	// sort the values by their frequency using the built in sort package
	slices.SortFunc(keys, func(a, b int) int {
		if valueMap[a] > valueMap[b] {
			return -1
		}
		if valueMap[a] < valueMap[b] {
			return 1
		}
		return 0
	})
	score := keys[0] * keys[1] * keys[2]
	return fmt.Sprintf("%d", score)
}

func run2(input string) string {
	lines := strings.Split(input, "\n")
	values := make([]int, len(lines))
	for i, line := range lines {
		fmt.Sscanf(line, "%d", &values[i])
	}
	valueMap := make(map[int]int)
	for _, value := range values {
		valueMap[value]++
	}
	keys := make([]int, 0, len(valueMap))
	for key := range valueMap {
		keys = append(keys, key)
	}
	// sort the values by their frequency using the built in sort package
	slices.SortFunc(keys, func(a, b int) int {
		if valueMap[a] < valueMap[b] {
			return -1
		}
		if valueMap[a] > valueMap[b] {
			return 1
		}
		return 0
	})
	score := keys[0] * keys[1] * keys[2]
	return fmt.Sprintf("%d", score)
}
