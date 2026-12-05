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

// minPeriod returns the smallest repeating pattern length (1..len(line)) that
// matches line, treating '?' as a wildcard that can match any byte.
func minPeriod(line string) int {
	// Unlike Python's `for ... else:` construct, Go uses a helper function with
	// early returns to keep nested loops clean and readable.
	for period := 1; period < len(line); period++ {
		if isValidPeriod(line, period) {
			return period
		}
	}
	return len(line)
}

func isValidPeriod(line string, period int) bool {
	for offset := range period {
		// In Go, indexing a string (line[pos]) yields a byte (uint8), which is
		// fast and safe for ASCII input. (For multi-byte Unicode text, you'd
		// iterate runes instead.) A zero-value byte (0) means "not yet seen".
		var expected byte
		// Stepping by `period` directly replaces Python's `math.Ceil` + `continue`.
		for pos := offset; pos < len(line); pos += period {
			ch := line[pos]
			if ch == '?' {
				continue
			}
			if expected == 0 {
				expected = ch
			} else if ch != expected {
				return false
			}
		}
	}
	return true
}

func p1(lines []string) int {
	total := 0
	for _, line := range lines {
		total += minPeriod(line)
	}
	return total
}

func p2(lines []string) int {
	// strings.Builder efficiently concatenates strings without allocating
	// intermediate slices or strings on every iteration (similar to `''.join(...)`).
	var b strings.Builder
	for _, line := range lines {
		b.WriteString(strings.TrimSpace(line))
	}
	return p1([]string{b.String()})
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
