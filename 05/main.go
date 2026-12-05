package main

import (
	"fmt"
	"log"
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

func appendDigit(digits string, digit string, b bool) string {
	if len(digits) == 0 || value(digits) == 0 {
		return digit
	}
	if b && len(digits+digit) > 4 {
		return digits
	}
	return digits + digit
}

func value(digits string) int {
	if len(digits) == 0 {
		return 0
	}
	v, err := strconv.Atoi(digits)
	if err != nil {
		return 0
	}
	return v
}

func multiplyDigit(digits string, digit string, b bool) string {
	if len(digits) == 0 {
		return "0"
	}
	v := value(digits)
	m := value(digit)
	if b && v*m > 9999 {
		return digits
	}
	return strconv.Itoa(v * m)
}

func divideDigit(digits string, digit string, _ bool) string {
	if len(digits) == 0 {
		return "0"
	}
	v := value(digits)
	d := value(digit)
	if d == 0 {
		return "0"
	}
	return strconv.Itoa(v / d)
}

func replaceDigit(digits string, ft string, _ bool) string {
	f := string(ft[0])
	t := string(ft[1])
	return strings.ReplaceAll(digits, f, t)
}

func oct(digits string, _ string, b bool) string {
	octalString := ""
	v := value(digits)
	for v > 0 {
		octalString = strconv.Itoa(v%8) + octalString
		v /= 8
	}
	if len(octalString) == 0 {
		return "0"
	}
	if b && len(octalString) > 4 {
		return digits
	}
	return octalString
}

func bksp(digits string, _ string, _ bool) string {
	if len(digits) == 0 {
		return "0"
	}
	return digits[:len(digits)-1]
}

type Button struct {
	op    func(string, string, bool) string
	value string
}

func makeButton(s string) Button {
	if s == "bksp" {
		return Button{bksp, ""}
	} else if s == "oct" {
		return Button{oct, ""}
	} else if strings.Contains(s, "->") {
		f := string(s[0])
		t := string(s[3])
		return Button{replaceDigit, f + t}
	} else if s[0] == '*' {
		return Button{multiplyDigit, string(s[1])}
	} else if s[0] == '/' {
		return Button{divideDigit, string(s[1])}
	}
	return Button{appendDigit, s}
}

func run(input string) string {
	buttonStrings := strings.Split(input, " ")
	var buttons []Button

	for _, s := range buttonStrings {
		buttons = append(buttons, makeButton(s[1:len(s)-1]))
	}
	values := map[int]struct{}{}
	values[0] = struct{}{}
	for _, b := range buttons {
		result := "0"
		result = b.op(result, b.value, false)
		values[value(result)] = struct{}{}
		for _, b2 := range buttons {
			result2 := b2.op(result, b2.value, false)
			values[value(result2)] = struct{}{}
			for _, b3 := range buttons {
				result3 := b3.op(result2, b3.value, false)
				values[value(result3)] = struct{}{}
			}
		}
	}
	total := 0
	for v := range values {
		total += v
	}
	return strconv.Itoa(total)
}

func getAllValues(buttons []Button, result string, values map[int]struct{}) map[int]struct{} {
	for _, b := range buttons {
		result2 := b.op(result, b.value, true)
		if _, ok := values[value(result2)]; ok {
			continue
		}
		values[value(result2)] = struct{}{}
		values = getAllValues(buttons, result2, values)
	}
	return values
}

func run2(input string) string {
	buttonStrings := strings.Split(input, " ")
	var buttons []Button

	for _, s := range buttonStrings {
		buttons = append(buttons, makeButton(s[1:len(s)-1]))
	}
	values := map[int]struct{}{}
	values[0] = struct{}{}
	values = getAllValues(buttons, "0", values)

	total := 0
	for v := range values {
		total += v
	}
	return strconv.Itoa(total)
}
