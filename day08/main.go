package main

import (
	"fmt"
	"math"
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

func parseParams(lines []string) (string, int, int, error) {
	if len(lines) < 3 {
		return "", 0, 0, fmt.Errorf("expected at least 3 lines, got %d", len(lines))
	}
	values := make([]string, 3)
	for i := range 3 {
		_, after, ok := strings.Cut(lines[i], ":")
		if !ok {
			return "", 0, 0, fmt.Errorf("line %d missing ':'", i+1)
		}
		values[i] = strings.TrimSpace(after)
	}
	start, err := strconv.Atoi(values[1])
	if err != nil {
		return "", 0, 0, fmt.Errorf("invalid start %q: %w", values[1], err)
	}
	length, err := strconv.Atoi(values[2])
	if err != nil {
		return "", 0, 0, fmt.Errorf("invalid length %q: %w", values[2], err)
	}
	return values[0], start, length, nil
}

func stepsForChars(chars int) int {
	if chars <= 0 {
		return 0
	}
	return int(math.Ceil((1 + math.Sqrt(float64(8*chars+1))) / 2))
}

func genBytes(seed string, steps int) []byte {
	added := (steps + 1) * (steps + 2) / 2
	buf := make([]byte, len(seed), len(seed)+added)
	copy(buf, seed)

	for step := range steps + 1 {
		for i := 2 * step; i >= step; i-- {
			buf = append(buf, buf[i])
		}
	}
	return buf
}

func solve(lines []string, startOffset int) string {
	seed, start, length, err := parseParams(lines)
	if err != nil {
		panic(err)
	}
	start += startOffset

	origSeedLen := len(seed)
	charsToGenerate := start + length - origSeedLen
	stepsNeeded := stepsForChars(charsToGenerate)
	charsToAllowStepsNeeded := 2*stepsNeeded - origSeedLen
	actualGenSteps := stepsForChars(charsToAllowStepsNeeded)

	buf := genBytes(seed, actualGenSteps)
	if len(buf) >= start+length {
		return string(buf[start-1 : start-1+length])
	}

	startPos := stepsNeeded - 1
	bufferAtEnd := (stepsNeeded*(stepsNeeded-1)/2 + origSeedLen) - (start + length) + 1
	startSeq := bufferAtEnd

	out := make([]byte, 0, length)
	for len(out) < length {
		out = append(out, buf[startSeq+startPos-1])
		startSeq++
		if startSeq >= startPos {
			startPos--
			startSeq = 0
		}
	}
	slices.Reverse(out)
	return string(out)
}

func p1(lines []string) string {
	return solve(lines, 0)
}

func p2(lines []string) string {
	return solve(lines, 100_000_000_000_000)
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

	fmt.Printf("1: %s\n", p1(lines))
	fmt.Printf("2: %s\n", p2(lines))
}
