package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// button represents a single calculator button.
//
// Python vs Go: In Python, Button is a class storing a label and a lambda
// closure. In Go, there are no classes; instead we define a struct with a
// function field (or a method on a type). First-class functions and closures
// work very similarly in both languages.
type button struct {
	label string
	op    func(int) int
}

func (b button) press(val int) int {
	return b.op(val)
}

// newButton parses a token (e.g. "9", "*9", "/2", "1->9", "oct", "bksp") into a button.
//
// Python vs Go:
//   - Go uses a `switch` statement instead of `if / elif / else`. Unlike C,
//     Go switch cases do not fall through by default.
//   - Go has no implicit string-to-int conversion and does not panic-ignore
//     errors; `strconv.Atoi` returns `(int, error)`.
func newButton(token string) button {
	switch {
	case token == "bksp":
		return button{
			label: token,
			op: func(x int) int {
				// In Go, integer division truncates toward zero, so x / 10
				// matches Python's `0 if abs(x) < 10 else int(str(x)[0:-1])`
				// without allocating a string.
				return x / 10
			},
		}

	case token == "oct":
		return button{
			label: token,
			op: func(x int) int {
				// Python's `oct(x)[2:]` formats base-8 with a "0o" prefix and
				// slices it off. Go's `strconv.FormatInt(int64(x), 8)` formats
				// directly in base 8 without a prefix, then `strconv.Atoi`
				// re-parses those octal digits as a base-10 integer.
				octStr := strconv.FormatInt(int64(x), 8)
				val, _ := strconv.Atoi(octStr)
				return val
			},
		}

	case strings.HasPrefix(token, "*"):
		factor, _ := strconv.Atoi(token[1:])
		return button{
			label: token,
			op: func(x int) int {
				return x * factor
			},
		}

	case strings.HasPrefix(token, "/"):
		divisor, _ := strconv.Atoi(token[1:])
		return button{
			label: token,
			op: func(x int) int {
				// Go's `/` on integers is already integer division (like Python's `//` for non-negative numbers).
				return x / divisor
			},
		}

	case strings.Contains(token, "->"):
		// Splitting on "->" is safer than indexing op[0] and op[3] (which assumes
		// single-byte ASCII digits).
		parts := strings.SplitN(token, "->", 2)
		from, to := parts[0], parts[1]
		return button{
			label: token,
			op: func(x int) int {
				replaced := strings.ReplaceAll(strconv.Itoa(x), from, to)
				val, _ := strconv.Atoi(replaced)
				return val
			},
		}

	default:
		digit, _ := strconv.Atoi(token)
		return button{
			label: token,
			op: func(x int) int {
				if x == 0 {
					return digit
				}
				val, _ := strconv.Atoi(strconv.Itoa(x) + token)
				return val
			},
		}
	}
}

// parseButtons converts raw input lines into a slice of buttons.
//
// Python vs Go: `strings.Fields` splits on any run of whitespace (just like
// Python's `.split()` with no arguments), and `strings.NewReplacer` performs
// multiple character replacements in a single pass.
func parseButtons(lines []string) []button {
	replacer := strings.NewReplacer("[", "", "]", "")
	var buttons []button
	for _, line := range lines {
		cleaned := replacer.Replace(line)
		for _, tok := range strings.Fields(cleaned) {
			buttons = append(buttons, newButton(tok))
		}
	}
	return buttons
}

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

// pressButtons explores all values reachable within `rem` button presses.
//
// Python vs Go:
//   - Go has no built-in `set` type. The idiomatic equivalent is
//     `map[int]struct{}`: the empty struct `struct{}` occupies 0 bytes of memory.
//   - Maps in Go are reference types (backed by a pointer to a runtime hash map).
//     Passing `seen` into the recursive helper mutates the caller's map directly,
//     avoiding Python's `seen = seen.union(...)` which allocates a new set on
//     every recursive call.
func pressButtons(buttons []button, curVal int, rem int, seen map[int]struct{}) {
	if rem < 0 {
		return
	}
	seen[curVal] = struct{}{}
	for _, b := range buttons {
		pressButtons(buttons, b.press(curVal), rem-1, seen)
	}
}

func sumKeys(m map[int]struct{}) int {
	total := 0
	for k := range m {
		total += k
	}
	return total
}

func p1(lines []string) int {
	buttons := parseButtons(lines)
	seen := make(map[int]struct{})
	pressButtons(buttons, 0, 3, seen)
	return sumKeys(seen)
}

// p2 finds all values < 10000 reachable from 0 via breadth-first search (BFS).
//
// Python vs Go:
//   - In Python, `seen` was a list and `not ret in seen` performed an O(N)
//     linear scan on every button press.
//   - In Go, we separate the BFS queue (`[]int`) from the membership set
//     (`map[int]struct{}`) so membership checks are O(1).
func p2(lines []string) int {
	buttons := parseButtons(lines)

	// Map literal syntax: `map[int]struct{}` is the type (keys are ints, values
	// are empty 0-byte structs), and `{0: {}}` initializes it with key `0`
	// mapped to an empty struct value `{}` (shorthand for `struct{}{}` inside
	// a composite literal).
	seen := map[int]struct{}{0: {}}

	// Slice literal syntax: `[]int{0}` creates a dynamic slice of ints
	// containing `[0]` (analogous to Python's `seen = [0]`).
	queue := []int{0}

	// Go has no `while` keyword; `for` handles all loops. This 3-part `for`
	// loop (init; condition; post) re-evaluates `len(queue)` on every
	// iteration, so appending to `queue` inside the loop keeps it going,
	// just like Python's `while cur < len(seen):`.
	for cur := 0; cur < len(queue); cur++ {
		val := queue[cur]

		// `range buttons` yields `(index, element)` on each iteration, similar
		// to Python's `for i, b in enumerate(buttons):`. The blank identifier
		// `_` discards the index because we only need `b`.
		for _, b := range buttons {
			next := b.press(val)
			if next < 10000 {
				// Two-part `if` + "comma ok" idiom:
				//   1. `_, ok := seen[next]` looks up `next` in the map. A Go map
				//      lookup can return two values: `(value, existsBool)`. We
				//      discard the value (`struct{}`) with `_` and capture the
				//      boolean in `ok`. (Both `_` and `ok` are scoped to this `if`.)
				//   2. `; !ok` is the condition: run the body only if `next` was
				//      NOT already in `seen` (equivalent to `if next not in seen:`).
				if _, ok := seen[next]; !ok {
					// `struct{}` is the type; the trailing `{}` constructs an
					// instance of that empty struct to store as the map value.
					seen[next] = struct{}{}

					// Unlike Python's `list.append(x)` which mutates in place,
					// Go's `append` returns a new slice header (in case the
					// underlying array had to be reallocated), so we must assign
					// the result back to `queue`.
					queue = append(queue, next)
				}
			}
		}
	}

	return sumKeys(seen)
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
