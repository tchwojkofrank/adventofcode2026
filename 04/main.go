package main

import (
	"fmt"
	"log"
	"os"
	"regexp"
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

func regexMatch(codeRE *regexp.Regexp, instructions string) bool {
	return codeRE.MatchString(instructions)
}

func compileCode(code []rune, length int) (int, error) {
	chunks := slices.Chunk(code, length)
	compiledString := ""
	for i := 0; i < length; i++ {
		r := '?'
		for c := range chunks {
			if i < len(c) && c[i] != '?' {
				if r == '?' {
					r = c[i]
				} else if r != c[i] {
					return 0, fmt.Errorf("inconsistent character at position %d: %c vs %c", i, r, c[i])
				}
			}
		}
		compiledString += string(r)
	}
	return len(compiledString), nil
}

func run(input string) string {
	lines := strings.Split(input, "\n")
	totalScore := 0
	for _, line := range lines {
		code := []rune(line)
		score := 0
		for length := 1; length <= len(code) && score == 0; length++ {
			compiled, err := compileCode(code, length)
			if err == nil {
				score = compiled
			}
		}
		totalScore += score
	}
	return fmt.Sprintf("%d", totalScore)
}

func run2(input string) string {
	line := strings.ReplaceAll(input, "\n", "")
	for length := 1; length <= len(line); length++ {
		compiled, err := compileCode([]rune(line), length)
		if err == nil {
			return fmt.Sprintf("%d", compiled)
		}
	}
	return "No valid compilation found"
}
