package main

import (
	"fmt"
	"log"
	"maps"
	"math"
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

func connect(instruction string, connections map[string][]string, connectionCounts map[string]int) {
	parts := strings.Split(instruction, "-")
	start := parts[0]
	endStrings := strings.Split(parts[1], ",")
	for _, end := range endStrings {
		if _, ok := connections[start]; !ok {
			connections[start] = make([]string, 0)
		}
		if _, ok := connections[end]; !ok {
			connections[end] = make([]string, 0)
		}
		connections[start] = append(connections[start], end)
		connections[end] = append(connections[end], start)
		connectionCounts[start] += 1
		connectionCounts[end] += 1
	}
}

func mapConnections(lines []string) (map[string][]string, map[string]int) {
	connections := make(map[string][]string)
	connectionCounts := make(map[string]int)
	for _, line := range lines {
		connect(line, connections, connectionCounts)
	}
	return connections, connectionCounts
}

func getCornersAndEdges(connectionCounts map[string]int) map[string]struct{} {
	cornersAndEdges := make(map[string]struct{})
	for node, count := range connectionCounts {
		if count < 4 {
			cornersAndEdges[node] = struct{}{}
		}
	}
	return cornersAndEdges
}

func getCorner(connectionCounts map[string]int) string {
	for node, count := range connectionCounts {
		if count < 3 {
			return node
		}
	}
	return ""
}

func edgeCount(n string, connections map[string][]string) int {
	return len(connections[n])
}

func getNextNodes(current map[string]struct{}, visited map[string]struct{}, connections map[string][]string) map[string]struct{} {
	next := make(map[string]struct{})
	for c, _ := range current {
		neighbors := connections[c]
		for _, n := range neighbors {
			if _, ok := visited[n]; !ok {
				next[n] = struct{}{}
				visited[n] = struct{}{}
			}
		}
	}
	return next
}

var Center string

func run(input string) string {
	lines := strings.Split(input, "\n")
	connections, connectionCounts := mapConnections(lines)
	current := getCornersAndEdges(connectionCounts)
	visited := maps.Clone(current)
	for len(current) > 1 {
		next := getNextNodes(current, visited, connections)
		current = next
	}
	for n, _ := range current {
		Center = n
		return n
	}
	return "No center found"
}

type Point struct {
	x, y int
}

func countUnvisitedNeighbors(n string, connections map[string][]string, visited map[string]struct{}) int {
	neighbors := connections[n]
	count := 0
	for _, neighbor := range neighbors {
		if _, ok := visited[neighbor]; !ok {
			count++
		}
	}
	return count
}

func I(p Point) Point {
	return p
}

func R(p Point) Point {
	return Point{-p.y, p.x}
}

func R2(p Point) Point {
	return R(R(p))
}

func R3(p Point) Point {
	return R(R(R(p)))
}

func V(p Point) Point {
	return Point{p.x, -p.y}
}

func VR(p Point) Point {
	return V(R(p))
}

func VR2(p Point) Point {
	return V(R2(p))
}

func VR3(p Point) Point {
	return V(R3(p))
}

type Transform func(Point) Point

var transforms = []Transform{I, R, R2, R3, V, VR, VR2, VR3}

func run2(input string) string {
	lines := strings.Split(input, "\n")
	connections, connectionCounts := mapConnections(lines)
	total := len(connections)
	width := int(math.Sqrt(float64(total)))
	coords := make([][]string, width)
	for y := range coords {
		coords[y] = make([]string, width)
	}
	lookup := make(map[string]Point)

	// pick a corner
	corner := getCorner(connectionCounts)
	visited := make(map[string]struct{})
	coords[0][0] = corner
	lookup[corner] = Point{0, 0}
	visited[corner] = struct{}{}
	// pick a neighbor and call it "right"
	current := corner
	downDone := false
	p := Point{1, 0}
	for !downDone && p.y < width {
		p.x = 1
		rightDone := false
		startRow := current
		for !rightDone && p.x < width {
			// move right, find the first neighbor that has two unvisited neighbors
			// if it's not the first row, make sure that there is a neighbor above
			found := false
			neighbors := connections[current]
			var rightN string
			for i := 0; i < len(neighbors) && !found; i++ {
				n := neighbors[i]
				if _, ok := visited[n]; ok {
					continue
				}
				if countUnvisitedNeighbors(n, connections, visited) <= 2 {
					if p.y > 0 {
						// make sure the canddiate has a neighbor above it
						nneighbors := connections[n]
						isNextRow := false
						for _, nn := range nneighbors {
							c, ok := lookup[nn]
							if ok && c.y == p.y-1 {
								isNextRow = true
								break
							}
						}
						if isNextRow {
							rightN = n
							found = true
						}
					} else {
						rightN = n
						found = true
					}
				}
			}
			if found {
				coords[p.y][p.x] = rightN
				lookup[rightN] = p
				visited[rightN] = struct{}{}
				current = rightN
				p.x += 1
			} else {
				rightDone = true
			}
		}
		// move right is done, now move down
		// go back to the start of the row, and find the unvisited neighbor
		found := false
		p.x = 0
		p.y += 1
		if p.y < width {
			neighbors := connections[startRow]
			for i := 0; !found && i < len(neighbors); i++ {
				if _, ok := visited[neighbors[i]]; ok {
					continue
				}
				if countUnvisitedNeighbors(neighbors[i], connections, visited) < 2 {
					found = true
				}
				current = neighbors[i]
				visited[current] = struct{}{}
				coords[p.y][p.x] = current
				lookup[current] = p
			}
		} else {
			downDone = true
		}
	}

	q1 := Point{47, 30}
	q2 := Point{29, 59}
	q3 := Point{56, 35}

	p1 := lookup["1"]
	p2 := lookup["2"]
	p3 := lookup["3"]
	p2026 := lookup["2026"]

	// test info
	if strings.HasPrefix(os.Args[1], "test") {
		q1 = Point{11, 20}
		q2 = Point{10, 22}
		q3 = Point{12, 20}
		p2026 = lookup["7"]
	}

	// transforms
	// I, +90, +180, +270, with or without a flip
	// find the differences between pairs of points
	p21 := Point{p2.x - p1.x, p2.y - p1.y}
	q21 := Point{q2.x - q1.x, q2.y - q1.y}

	p32 := Point{p3.x - p2.x, p3.y - p2.y}
	q32 := Point{q3.x - q2.x, q3.y - q2.y}

	p13 := Point{p1.x - p3.x, p1.y - p3.y}
	q13 := Point{q1.x - q3.x, q1.y - q3.y}

	tr := Transform(I)
	for _, t := range transforms {
		if t(p21) == q21 && t(p32) == q32 && t(p13) == q13 {
			tr = t
			break
		}
	}

	off1 := Point{q1.x - tr(p1).x, q1.y - tr(p1).y}
	off2 := Point{q2.x - tr(p2).x, q2.y - tr(p2).y}
	off3 := Point{q3.x - tr(p3).x, q3.y - tr(p3).y}

	offset := off1
	if offset.x == 0 {
		offset.x = off2.x
		if offset.x == 0 {
			offset.x = off3.x
		}
	}
	if offset.y == 0 {
		offset.y = off2.y
		if offset.y == 0 {
			offset.y = off3.y
		}
	}

	result := tr(p2026)
	result.x += offset.x
	result.y += offset.y

	center := lookup[Center]
	fmt.Printf("Center %v at %d\n", Center, center)

	centerTr := tr(center)
	centerTr.x += offset.x
	centerTr.y += offset.y
	fmt.Printf("Center transformed %v at %d\n", Center, centerTr)

	return fmt.Sprintf("%d,%d", result.x, result.y)
}
