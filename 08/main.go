package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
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

func getSeed(l string) string {
	return strings.TrimPrefix(l, "Seed: ")
}

func getStart(l string) int {
	startString := strings.TrimPrefix(l, "Password start: ")
	start, _ := strconv.Atoi(startString)
	return start
}

func getLength(l string) int {
	lengthString := strings.TrimPrefix(l, "Password length: ")
	length, _ := strconv.Atoi(lengthString)
	return length
}

func getChar(seed string, n int) byte {
	// pascal group = 1/2(sqrt(1 + 8x) - 1)
	if n < len(seed) {
		return seed[n]
	}
	x := n - len(seed)
	pascalGroup := int(0.5 * (math.Sqrt(1.0+8.0*float64(x)) - 1))
	startIndexGroup := pascalGroup * (pascalGroup + 1) / 2
	pascalGroupLength := pascalGroup + 1
	groupIndex := x - startIndexGroup
	reverseGroupIndex := pascalGroupLength - groupIndex - 1
	// the group starts from pascalGroup and goes to pascalGroup + pascalGroupLength -1
	return getChar(seed, pascalGroup+reverseGroupIndex)
}

func getPassword(seed string, start int, length int) string {
	pw := ""
	s := start - 1
	for i := s; i < s+length; i++ {
		c := getChar(seed, i)
		pw = pw + string(c)
	}
	return pw
}

func run(input string) string {
	lines := strings.Split(input, "\n")
	seed := getSeed(lines[0])
	start := getStart(lines[1])
	length := getLength(lines[2])
	pw := getPassword(seed, start, length)
	return pw
}

func run2(input string) string {
	lines := strings.Split(input, "\n")
	seed := getSeed(lines[0])
	start := getStart(lines[1]) + 100000000000000
	length := getLength(lines[2])
	pw := getPassword(seed, start, length)
	return pw
}
