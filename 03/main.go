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

type Point struct {
	x int
	y int
}

type TreeMap struct {
	m      map[Point]struct{}
	height int
	width  int
}

func makeTreeMap(lines []string) TreeMap {
	treeMap := TreeMap{m: make(map[Point]struct{}), height: len(lines), width: len(lines[0])}
	for y, line := range lines {
		for x, char := range line {
			if char == '#' {
				treeMap.m[Point{x, y}] = struct{}{}
			}
		}
	}
	return treeMap
}

func (tm TreeMap) nextHFrom(point Point) (Point, error) {
	for x := point.x + 1; x < tm.width; x++ {
		if _, ok := tm.m[Point{x, point.y}]; ok {
			return Point{x, point.y}, nil
		}
	}
	return Point{}, fmt.Errorf("no tree found to the right of %v", point)
}

func (tm TreeMap) nextVFrom(point Point) (Point, error) {
	for y := point.y + 1; y < tm.height; y++ {
		if _, ok := tm.m[Point{point.x, y}]; ok {
			return Point{point.x, y}, nil
		}
	}
	return Point{}, fmt.Errorf("no tree found below %v", point)
}

func (tm TreeMap) squaresFrom(point Point) int {
	// fmt.Printf("Checking squares from point: %v\n", point)
	count := 0
	for x := point.x + 1; x < tm.width; x++ {
		if _, ok := tm.m[Point{x, point.y}]; !ok {
			continue
		}
		nextH := Point{x, point.y}
		checkVPoint := Point{point.x, point.y + (nextH.x - point.x)}
		checkHVPoint := Point{nextH.x, point.y + (nextH.x - point.x)}
		if _, ok := tm.m[checkVPoint]; ok {
			if _, ok := tm.m[checkHVPoint]; ok {
				// fmt.Printf("Square found: %v, %v, %v, %v\n", point, nextH, checkVPoint, checkHVPoint)
				count++
			}
		}
	}
	return count
}

func run(input string) string {
	treeMap := makeTreeMap(strings.Split(input, "\n"))
	squareCount := 0
	for point := range treeMap.m {
		squareCount += treeMap.squaresFrom(point)
	}
	return fmt.Sprintf("%d", squareCount)
}

func (tm TreeMap) squaresFrom2(point Point) int {
	count := 0
	for p2 := range tm.m {
		dx := p2.x - point.x
		dy := p2.y - point.y
		if dx > 0 && dy >= 0 {
			// Check if the other two points exist
			p3 := Point{p2.x - dy, p2.y + dx}
			p4 := Point{p3.x - dx, p3.y - dy}
			if _, ok := tm.m[p3]; ok {
				if _, ok := tm.m[p4]; ok {
					count++
				}
			}
		}
	}
	return count
}

func run2(input string) string {
	treeMap := makeTreeMap(strings.Split(input, "\n"))
	squareCount := 0
	for point := range treeMap.m {
		squareCount += treeMap.squaresFrom2(point)
	}
	return fmt.Sprintf("%d", squareCount)
}
