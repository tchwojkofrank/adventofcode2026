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

type Direction int8

const (
	B    Direction = 0
	N    Direction = 1
	E    Direction = 2
	S    Direction = 4
	W    Direction = 8
	NE   Direction = N + E
	NS   Direction = N + S
	NW   Direction = N + W
	SE   Direction = E + S
	EW   Direction = E + W
	SW   Direction = S + W
	NES  Direction = NE + S
	NEW  Direction = NE + W
	NSW  Direction = NS + W
	SEW  Direction = SE + W
	NEWS Direction = NES + W
	U    Direction = 16
)

type Tile struct {
	d Direction
}

var mapping = map[byte]Direction{
	'#': B,
	'.': U,
	'F': SE,
	'7': SW,
	'J': NW,
	'L': NE,
	'|': NS,
	'-': EW,
}

var costMap = map[Direction]int{
	SE: 5,
	SW: 7,
	NW: 13,
	NE: 11,
	NS: 2,
	EW: 3,
}

func makeBoard(input string) [][]Tile {
	lines := strings.Split(input, "\n")
	board := make([][]Tile, len(lines))
	for y := 0; y < len(lines); y++ {
		board[y] = make([]Tile, len(lines[y]))
		for x := 0; x < len(board[y]); x++ {
			board[y][x] = Tile{mapping[lines[y][x]]}
		}
	}
	return board
}

func deduceJunction(board [][]Tile, x int, y int) bool {
	deduced := false
	height := len(board)
	width := len(board[0])
	if board[y][x].d != U {
		return false
	}
	openDirections := B
	openCounts := 0
	// check N
	if y-1 >= 0 {
		if board[y-1][x].d&S != 0 {
			openDirections |= N
			openCounts++
		}
	}
	// check E
	if x+1 < width {
		if board[y][x+1].d&W != 0 {
			openDirections |= E
			openCounts++
		}
	}
	// check S
	if y+1 < height {
		if board[y+1][x].d&N != 0 {
			openDirections |= S
			openCounts++
		}
	}
	// check W
	if x-1 >= 0 {
		if board[y][x-1].d&E != 0 {
			openDirections |= W
			openCounts++
		}
	}

	if openCounts == 2 {
		board[y][x].d = openDirections
		deduced = true
		return deduced
	}

	// check again for unknown directions
	// check N
	if y-1 >= 0 {
		if board[y-1][x].d == U {
			openDirections |= N
			openCounts++
		}
	}
	// check E
	if x+1 < width {
		if board[y][x+1].d == U {
			openDirections |= E
			openCounts++
		}
	}
	// check S
	if y+1 < height {
		if board[y+1][x].d == U {
			openDirections |= S
			openCounts++
		}
	}
	// check W
	if x-1 >= 0 {
		if board[y][x-1].d == U {
			openDirections |= W
			openCounts++
		}
	}

	if openCounts == 2 {
		board[y][x].d = openDirections
		deduced = true
	}

	return deduced
}

func deduceBoard(board [][]Tile) int {
	count := 0
	for y := 0; y < len(board); y++ {
		for x := 0; x < len(board[y]); x++ {
			if deduceJunction(board, x, y) {
				count++
			}
		}
	}
	return count
}

func boardCost(board [][]Tile) int {
	total := 0
	for y := 0; y < len(board); y++ {
		for x := 0; x < len(board[y]); x++ {
			baseCost := costMap[board[y][x].d]
			cost := baseCost * (1 + 1000*x + y)
			total += cost
		}
	}
	return total
}

func printBoard(board [][]Tile) {
	for y := 0; y < len(board); y++ {
		for x := 0; x < len(board[y]); x++ {
			switch board[y][x].d {
			case U:
				fmt.Print(".")
			case NE:
				fmt.Print("L")
			case NS:
				fmt.Printf("|")
			case NW:
				fmt.Printf("J")
			case SE:
				fmt.Printf("F")
			case EW:
				fmt.Printf("-")
			case SW:
				fmt.Printf("7")
			case B:
				fmt.Printf("#")
			}
		}
		fmt.Printf("\n")
	}
	fmt.Printf("\n")
}

func run(input string) string {
	board := makeBoard(input)
	stuck := false
	// printBoard(board)
	for !stuck {
		count := deduceBoard(board)
		// printBoard(board)
		if count == 0 {
			stuck = true
		}
	}
	cost := boardCost(board)
	return fmt.Sprintf("%d", cost)
}

func run2(input string) string {
	return ""
}
