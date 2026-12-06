package main

import (
	"fmt"
	"log"
	"maps"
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
		return n
	}
	return "No center found"
}

func run2(input string) string {
	return ""
}
