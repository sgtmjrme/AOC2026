#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 ]] || ! [[ "$1" =~ ^[0-9]+$ ]]; then
  echo "Usage: $0 <day-number>"
  exit 1
fi

day_num=$((10#$1))
day_dir=$(printf "day%02d" "$day_num")

if [[ -e "$day_dir" ]]; then
  echo "Directory $day_dir already exists."
  exit 1
fi

mkdir -p "$day_dir"

cat > "$day_dir/day$(printf "%02d" "$day_num").py" << 'EOF'
#!/usr/bin/env python3
from pathlib import Path

HERE = Path(__file__).resolve().parent
SAMPLE = HERE / "sample.txt"
INPUT = HERE / "input.txt"


def parse(path: Path) -> list[str]:
    return path.read_text().splitlines()


def p1(lines: list[str]) -> int:
    return 0


def p2(lines: list[str]) -> int:
    return 0


def main() -> None:
    lines = parse(SAMPLE)
    print(f"1: {p1(lines)}")
    print(f"2: {p2(lines)}")


if __name__ == "__main__":
    main()
EOF
chmod +x "$day_dir/day$(printf "%02d" "$day_num").py"

cat > "$day_dir/main.go" << 'EOF'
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

func p1(lines []string) int {
	return 0
}

func p2(lines []string) int {
	return 0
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
EOF

cat > "$day_dir/main_test.go" << 'EOF'
package main

import "testing"

func TestSample(t *testing.T) {
	lines, err := parse("sample.txt")
	if err != nil {
		t.Fatalf("failed to read sample.txt: %v", err)
	}

	if got := p1(lines); got != 0 {
		t.Errorf("p1(sample) = %d, want 0", got)
	}
	if got := p2(lines); got != 0 {
		t.Errorf("p2(sample) = %d, want 0", got)
	}
}
EOF

touch "$day_dir/sample.txt" "$day_dir/input.txt"
echo "Created $day_dir/"
