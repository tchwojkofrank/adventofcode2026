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

type Op uint8

const (
	opAt = iota
	opBetween
	opRelative
)

const (
	isAt      = "is at "
	isBetween = "is between "
	is        = "is "
)

type Point struct {
	x, y int
}

func (p Point) add(q Point) Point {
	return Point{p.x + q.x, p.y + q.y}
}

type Instruction struct {
	name      string
	operation Op
	value     Point
	relA      string
	relB      string
}

var places = make(map[string]Point)

func getInstruction(line string) Instruction {
	var inst Instruction
	name, remains, _ := strings.Cut(line, " ")
	inst.name = name
	if strings.HasPrefix(remains, isAt) {
		remains = strings.TrimPrefix(remains, isAt)
		inst.operation = opAt
		values := strings.Split(remains, ",")
		inst.value.x, _ = strconv.Atoi(values[0])
		inst.value.y, _ = strconv.Atoi(values[1])
	} else if strings.HasPrefix(remains, isBetween) {
		remains = strings.TrimPrefix(remains, isBetween)
		parts := strings.Split(remains, " and ")
		inst.operation = opBetween
		inst.relA = parts[0]
		inst.relB = parts[1]
	} else {
		remains = strings.TrimPrefix(remains, is)
		parts := strings.Split(remains, " from ")
		inst.operation = opRelative
		values := strings.Split(parts[0], ",")
		inst.value.x, _ = strconv.Atoi(values[0])
		inst.value.y, _ = strconv.Atoi(values[1])
		inst.relA = parts[1]
	}
	return inst
}

func getInstructions(lines []string) []Instruction {
	instructions := make([]Instruction, 0)
	for _, line := range lines {
		i := getInstruction(line)
		instructions = append(instructions, i)
	}
	return instructions
}

func applyInstruction(inst Instruction) error {
	if _, ok := places[inst.name]; ok {
		return nil
	}
	switch inst.operation {
	case opAt:
		places[inst.name] = inst.value
	case opBetween:
		pA, ok := places[inst.relA]
		if !ok {
			return fmt.Errorf("%s not defined yet", inst.relA)
		}
		pB, ok := places[inst.relB]
		if !ok {
			return fmt.Errorf("%d not defined yet", inst.relB)
		}
		places[inst.name] = Point{(pA.x + pB.x) / 2, (pA.y + pB.y) / 2}
	case opRelative:
		pA, ok := places[inst.relA]
		if !ok {
			return fmt.Errorf("%d not defined yet", inst.relA)
		}
		places[inst.name] = pA.add(inst.value)
	}
	return nil
}

func applyAll(instructions []Instruction) {
	for _, i := range instructions {
		applyInstruction(i)
	}
}

func run(input string) string {
	lines := strings.Split(input, "\n")
	instructions := getInstructions(lines)
	s, found := places["SHOVEL"]
	for !found {
		applyAll(instructions)
		s, found = places["SHOVEL"]
	}
	return fmt.Sprintf("%v", s)
}

func run2(input string) string {
	return ""
}
