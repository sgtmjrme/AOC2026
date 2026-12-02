package main

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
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

type freqEntry struct {
	val   int
	count int
}

func solve(lines []string, highest bool) int {
	counts := make(map[int]int)
	for _, line := range lines {
		v, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			continue
		}
		counts[v]++
	}

	entries := make([]freqEntry, 0, len(counts))
	for v, c := range counts {
		entries = append(entries, freqEntry{val: v, count: c})
	}

	slices.SortFunc(entries, func(a, b freqEntry) int {
		if highest {
			if c := cmp.Compare(b.count, a.count); c != 0 {
				return c
			}
		} else {
			if c := cmp.Compare(a.count, b.count); c != 0 {
				return c
			}
		}
		return cmp.Compare(a.val, b.val)
	})

	if len(entries) < 3 {
		return 0
	}
	return entries[0].val * entries[1].val * entries[2].val
}

func p1(lines []string) int {
	return solve(lines, true)
}

func p2(lines []string) int {
	return solve(lines, false)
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
