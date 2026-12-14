package main

import (
	"fmt"
	"log"
	"os"
	"slices"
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
	opInvBetween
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

func getInstruction(line string) []Instruction {
	instructions := make([]Instruction, 0)
	var inst Instruction
	name, remains, _ := strings.Cut(line, " ")
	inst.name = name
	if strings.HasPrefix(remains, isAt) {
		remains = strings.TrimPrefix(remains, isAt)
		inst.operation = opAt
		values := strings.Split(remains, ",")
		inst.value.x, _ = strconv.Atoi(values[0])
		inst.value.y, _ = strconv.Atoi(values[1])
		instructions = append(instructions, inst)
	} else if strings.HasPrefix(remains, isBetween) {
		// add A(unknown) is between B and C
		remains = strings.TrimPrefix(remains, isBetween)
		parts := strings.Split(remains, " and ")
		inst.operation = opBetween
		inst.relA = parts[0]
		inst.relB = parts[1]
		instructions = append(instructions, inst)
		// add the two inverses
		// add A is between B(unknown) and C
		// B = 2*A-C
		inst.name = parts[0]
		inst.operation = opInvBetween
		inst.relA = name
		inst.relB = parts[1]
		instructions = append(instructions, inst)
		// add A is between B and C(unknown)
		inst.name = parts[1]
		inst.operation = opInvBetween
		inst.relA = name
		inst.relB = parts[0]
		instructions = append(instructions, inst)
	} else {
		// add A is x,y from B
		remains = strings.TrimPrefix(remains, is)
		parts := strings.Split(remains, " from ")
		inst.operation = opRelative
		values := strings.Split(parts[0], ",")
		inst.value.x, _ = strconv.Atoi(values[0])
		inst.value.y, _ = strconv.Atoi(values[1])
		inst.relA = parts[1]
		instructions = append(instructions, inst)
		// add the inverse
		// B is -x,-y from A
		inst.operation = opRelative
		inst.value.x = -inst.value.x
		inst.value.y = -inst.value.y
		inst.name = parts[1]
		inst.relA = name
		instructions = append(instructions, inst)
	}
	return instructions
}

func getInstructions(lines []string) []Instruction {
	instructions := make([]Instruction, 0)
	for _, line := range lines {
		i := getInstruction(line)
		instructions = append(instructions, i...)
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
	case opInvBetween:
		// relA is between name(unknown) and relB
		pA, ok := places[inst.relA]
		if !ok {
		}
		pB, ok := places[inst.relB]
		if !ok {
		}
		places[inst.name] = Point{2*pA.x - pB.x, 2*pA.y - pB.y}
	case opRelative:
		pA, ok := places[inst.relA]
		if !ok {
			return fmt.Errorf("%d not defined yet", inst.relA)
		}
		places[inst.name] = pA.add(inst.value)
	}

	return nil
}

func applyAll(instructions []Instruction) int {
	count := 0
	for _, i := range instructions {
		if e := applyInstruction(i); e == nil {
			count++
		}
	}
	return count
}

func run(input string) string {
	lines := strings.Split(input, "\n")
	instructions := getInstructions(lines)
	s, found := places["SHOVEL"]
	for !found {
		applyAll(instructions)
		s, found = places["SHOVEL"]
	}
	return fmt.Sprintf("%d,%d", s.x, s.y)
}

var variables = make([]string, 0)
var variableIndices = make(map[string]int)
var variableValues = make(map[string]Point)
var newVariableIndices = make(map[string]int)
var newVariableValues = make(map[string]Point)

func addVariable(name string) {
	if _, ok := variableIndices[name]; !ok {
		variableIndices[name] = len(variables)
		variables = append(variables, name)
	}
}

func getVariables(line string) {
	parts := strings.Split(line, " is ")
	if strings.HasPrefix(parts[1], "at ") {
		addVariable(parts[0])
	} else if strings.HasPrefix(parts[1], "between ") {
		args := strings.TrimPrefix(parts[1], "between ")
		vars := strings.Split(args, " and ")
		addVariable(parts[0])
		addVariable(vars[0])
		addVariable(vars[1])
	} else {
		args := strings.Split(parts[1], " ")
		addVariable(parts[0])
		addVariable(args[len(args)-1])
	}
}

func makeRow(line string) []float64 {
	row := make([]float64, len(variables)+2)
	parts := strings.Split(line, " is ")
	if strings.HasPrefix(parts[1], "between ") {
		args := strings.TrimPrefix(parts[1], "between ")
		vars := strings.Split(args, " and ")
		// A is between B and C -> 2A = B+C -> 2A - B - C = 0
		aIndex := variableIndices[parts[0]]
		bIndex := variableIndices[vars[0]]
		cIndex := variableIndices[vars[1]]
		row[aIndex] = 2
		row[bIndex] = -1
		row[cIndex] = -1
	} else if strings.HasPrefix(parts[1], "at ") {
		arg := strings.TrimPrefix(parts[1], "at ")
		args := strings.Split(arg, ",")
		v1, _ := strconv.Atoi(args[0])
		v2, _ := strconv.Atoi(args[1])
		aIndex := variableIndices[parts[0]]
		row[aIndex] = 1
		row[len(row)-2] = float64(v1)
		row[len(row)-1] = float64(v2)
	} else {
		args := strings.Split(parts[1], " from ")
		values := strings.Split(args[0], ",")
		v1, _ := strconv.Atoi(values[0])
		v2, _ := strconv.Atoi(values[1])
		aIndex := variableIndices[parts[0]]
		bIndex := variableIndices[args[1]]
		// A = B + p -> A - B = p
		row[aIndex] = 1
		row[bIndex] = -1
		row[len(row)-2] = float64(v1)
		row[len(row)-1] = float64(v2)
	}

	return row
}

func makeMatrix(lines []string) [][]float64 {
	matrix := make([][]float64, len(lines))
	for i, line := range lines {
		matrix[i] = makeRow(line)
	}
	return matrix
}

func sortMatrix(matrix [][]float64, fromRow int) {
	slices.SortFunc(matrix[fromRow:], func(a []float64, b []float64) int {
		for i := 0; i < len(a); i++ {
			if a[i] != 0 {
				if b[i] == 0 || a[i] < b[i] {
					return -1
				} else if a[i] > b[i] {
					return 1
				}
			} else if b[i] != 0 {
				return 1
			}
		}
		return 0
	})
}

func reduceMatrix(matrix [][]float64, column int) {
	firstRow := -1
	ok := false
	for r := 0; r < len(matrix) && !ok; r++ {
		// make sure everything before the column is 0
		ok = true
		for c := 0; c < column && ok; c++ {
			if matrix[r][c] != 0 {
				ok = false
			}
		}
		if ok && matrix[r][column] != 0 {
			firstRow = r
		} else {
			ok = false
		}
	}
	if firstRow < 0 {
		return
	}
	cm := 1.0
	for r := firstRow + 1; cm != 0 && r < len(matrix); r++ {
		a := matrix[firstRow][column]
		b := matrix[r][column]
		cm = a * b
		if cm != 0 {
			// newRow = B*a - A*b
			for c := column; c < len(matrix[firstRow]); c++ {
				matrix[r][c] = matrix[r][c]*a - matrix[firstRow][c]*b
			}
		}
	}
}

func normalizeRow(matrix [][]float64, row int) {
	// find the first non-zero column
	col := 0
	for ; col < len(matrix[row])-2 && matrix[row][col] == 0; col++ {
	}
	if col >= len(matrix[row])-2 {
		return
	}
	m := matrix[row][col]
	if int(m) == 0 {
		return
	}
	for c := col; c < len(matrix[row]); c++ {
		matrix[row][c] /= m
	}
}

func solveRow(matrix [][]float64, row int) {
	l := len(matrix[row])
	x := matrix[row][l-2]
	y := matrix[row][l-1]
	// find the column
	c := 0
	for ; c < len(matrix[row])-2 && matrix[row][c] == 0; c++ {
	}
	if c >= len(matrix[row]) {
		return
	}
	col := c + 1
	for ; c < len(matrix[row])-2 && matrix[row][col] == 0; col++ {

	}
	if col < len(matrix[row])-2 {
		return
	}
	for r := row - 1; r >= 0; r-- {
		m := matrix[r][c]
		matrix[r][l-2] -= m * x
		matrix[r][l-1] -= m * y
		matrix[r][c] = 0.0
	}
	if c < len(variables) {
		variableValues[variables[c]] = Point{int(matrix[row][l-2]), int(matrix[row][l-1])}
	}
}

func solve(matrix [][]float64) {
	// printWholeMatrix(matrix)
	for c := 0; c < len(matrix[0])-2; c++ {
		sortMatrix(matrix, 0)
		reduceMatrix(matrix, c)
		// printWholeMatrix(matrix)
	}
	// printWholeMatrix(matrix)
	for r := len(matrix) - 1; r >= 0; r-- {
		normalizeRow(matrix, r)
		solveRow(matrix, r)
		// printWholeMatrix(matrix)
	}
}

func getAllVariables(lines []string) {
	for _, l := range lines {
		getVariables(l)
	}
}

func printMatrix(matrix [][]float64) {
	for _, row := range matrix {
		for x, v := range row {
			if x < len(row)-2 {
				if v != 0 {
					fmt.Printf("%v %v\t", v, variables[x])
				}
			} else {
				if x == len(row)-2 {
					fmt.Print(" =\t(")
				}
				fmt.Printf("\t%v", v)
				if x == len(row)-1 {
					fmt.Print("\t)\n")
				}
			}
		}
	}
	fmt.Print("\n\n\n")
}

func printWholeMatrix(matrix [][]float64) {
	for _, row := range matrix {
		for x, v := range row {
			if x == len(row)-2 {
				fmt.Print(" | ")
			}
			fmt.Printf("%3d ", int(v))
		}
		fmt.Print("\n")
	}
	fmt.Print("\n")
}

func resolve(matrix [][]float64) [][]float64 {
	newMatrix := make([][]float64, 0)
	// remove all rows that have independent columns
	columnValueCounts := make([]int, len(matrix[0])-2)
	for y, row := range matrix {
		foundValues := 0
		for x := 0; x < len(row)-2 && foundValues < 2; x++ {
			if matrix[y][x] != 0 {
				foundValues++
				columnValueCounts[x]++
			}
		}
		if foundValues >= 2 {
			newMatrix = append(newMatrix, row)
		}
	}
	// delete done columns from all the rows
	for y, r := range newMatrix {
		newRow := make([]float64, 0)
		for x, v := range r {
			if x < len(r)-2 {
				if columnValueCounts[x] > 0 {
					newVariableIndices[variables[x]] = len(newRow)
					newRow = append(newRow, v)
				}
			} else {
				newRow = append(newRow, v)
			}
		}
		newMatrix[y] = newRow
	}
	return newMatrix
}

func run2(input string) string {
	lines := strings.Split(input, "\n")
	getAllVariables(lines)
	matrix := makeMatrix(lines)
	solve(matrix)
	newMatrix := resolve(matrix)
	printMatrix(newMatrix)
	col := variableIndices["X"]
	xRow := 0
	for ; xRow < len(matrix); xRow++ {
		if matrix[xRow][col] != 0 {
			break
		}
	}
	if xRow >= len(matrix) {
		return "OH NO"
	}
	w := len(matrix[0]) - 2
	for r := 0; r < len(matrix); r++ {
		c := 0
		for ; c < len(matrix[r])-2 && matrix[r][c] == 0; c++ {
		}
		name := variables[c]
		fmt.Printf("%v at ( %d %d )\n", name, int(matrix[r][w]), int(matrix[r][w+1]))
	}
	l := len(matrix[xRow])
	x := Point{int(matrix[xRow][l-2]), int(matrix[xRow][l-1])}

	return fmt.Sprintf("%d,%d", x.x, x.y)
}
