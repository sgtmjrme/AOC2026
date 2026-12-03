package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func parse(filename string) ([]string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	trimmed := strings.TrimRight(string(data), "\r\n")
	if trimmed == "" {
		return nil, nil
	}
	return strings.Split(trimmed, "\n"), nil
}

var mapping = map[byte]map[byte]int{
	'r': {'r': 6, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5},
	'o': {'r': 5, 'o': 6, 'y': 1, 'g': 2, 'b': 3, 'v': 4},
	'y': {'r': 4, 'o': 5, 'y': 6, 'g': 1, 'b': 2, 'v': 3},
	'g': {'r': 3, 'o': 4, 'y': 5, 'g': 6, 'b': 1, 'v': 2},
	'b': {'r': 2, 'o': 3, 'y': 4, 'g': 5, 'b': 6, 'v': 1},
	'v': {'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6},
}

func p1(lines []string) int {
	if len(lines) == 0 {
		return 0
	}
	seq := strings.TrimSpace(lines[0])

	dist := 0
	prev := byte('r')
	for i := 0; i < len(seq); i++ {
		curr := seq[i]
		dist += mapping[prev][curr]
		prev = curr
	}
	return dist
}

func p2(lines []string) int {
	if len(lines) == 0 {
		return 0
	}
	seq := strings.TrimSpace(lines[0])

	counts := make(map[byte]int)
	for i := 0; i < len(seq); i++ {
		counts[seq[i]]++
	}

	dist := 0
	lastPlace := byte('r')
	order := []byte{'r', 'v', 'b', 'g', 'y', 'o'}
	for _, ch := range order {
		count := counts[ch]
		if count == 0 {
			continue
		}
		dist += mapping[lastPlace][ch]
		dist += (count - 1) * 6
		lastPlace = ch
	}
	return dist
}

func main() {
	inputPath := filepath.Join(".", "sample.txt")
	if len(os.Args) > 1 {
		inputPath = os.Args[1]
	}

	lines, err := parse(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading %s: %v\n", inputPath, err)
		os.Exit(1)
	}

	fmt.Printf("1: %d\n", p1(lines))
	fmt.Printf("2: %d\n", p2(lines))
}
