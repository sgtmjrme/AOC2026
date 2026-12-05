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

// isHash checks whether (r, c) is within the grid bounds and contains '#'.
// In Go, indexing a string (lines[r][c]) returns a byte (uint8), not a string
// or rune. That's O(1) and safe here because our input is ASCII ('.' and '#').
func isHash(lines []string, r, c int) bool {
	if r < 0 || r >= len(lines) || c < 0 || c >= len(lines[r]) {
		return false
	}
	return lines[r][c] == '#'
}

// isSquare assumes (r1, c1) and (r2, c2) are the top two corners of a square
// (with c2 > c1 and r2 >= r1) and checks whether the bottom two corners exist.
func isSquare(r1, c1, r2, c2 int, lines []string) bool {
	distRow := r2 - r1
	distCol := c2 - c1

	// Early returns keep nesting shallow (idiomatic Go).
	if r2+distCol >= len(lines) {
		return false // Falls off the bottom
	}
	if c1-distRow < 0 {
		return false // Falls off the left side
	}

	return isHash(lines, r1+distCol, c1-distRow) && isHash(lines, r2+distCol, c2-distRow)
}

// countSquares counts all valid squares in the grid.
// Both p1 and p2 share this helper so we don't duplicate the loop logic.
func countSquares(lines []string, allowDiag bool) int {
	// Precompute the column indices of '#' for each row.
	// Unlike Python's dict[int, list[int]], Go uses a slice of slices ([][]int)
	// when keys are dense 0..N-1 integers — faster and ordered by default.
	hashCols := make([][]int, len(lines))
	for r, line := range lines {
		// range over a string yields (byteIndex, rune).
		// Using 'ch' as a rune works for any character; comparing ch == '#'
		// compares rune literals (single quotes '' in Go, unlike "" for strings).
		for c, ch := range line {
			if ch == '#' {
				hashCols[r] = append(hashCols[r], c)
			}
		}
	}

	out := 0
	for row1 := range lines {
		// If allowDiag is false, we only check row2 == row1.
		// If allowDiag is true, row2 goes up to len(lines)-2 (same as Python's range(row1, len(lines)-1)).
		maxRow2 := row1
		if allowDiag && len(lines) >= 2 {
			maxRow2 = len(lines) - 2
		}

		for row2 := row1; row2 <= maxRow2; row2++ {
			for _, col1 := range hashCols[row1] {
				for _, col2 := range hashCols[row2] {
					if col2 <= col1 {
						continue
					}
					if isSquare(row1, col1, row2, col2, lines) {
						out++
					}
				}
			}
		}
	}
	return out
}

func p1(lines []string) int {
	return countSquares(lines, false)
}

func p2(lines []string) int {
	return countSquares(lines, true)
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
