#!/usr/bin/env python3
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
SAMPLE = HERE / "sample.txt"
INPUT = HERE / "input.txt"

mapping = {
    "r": {"r": 6, "o": 1, "y": 2, "g": 3, "b": 4, "v": 5},
    "o": {"r": 5, "o": 6, "y": 1, "g": 2, "b": 3, "v": 4},
    "y": {"r": 4, "o": 5, "y": 6, "g": 1, "b": 2, "v": 3},
    "g": {"r": 3, "o": 4, "y": 5, "g": 6, "b": 1, "v": 2},
    "b": {"r": 2, "o": 3, "y": 4, "g": 5, "b": 6, "v": 1},
    "v": {"r": 1, "o": 2, "y": 3, "g": 4, "b": 5, "v": 6},
}


def parse(path: Path) -> list[str]:
    return path.read_text().splitlines()


def p1(lines: list[str]) -> int:
    if not lines:
        return 0
    seq = lines[0].strip()
    dist = 0
    prev = "r"
    for c in seq:
        dist += mapping[prev][c]
        prev = c
    return dist


def p2(lines: list[str]) -> int:
    if not lines:
        return 0
    seq = lines[0].strip()
    counteach: dict[str, int] = {}
    for c in seq:
        counteach[c] = counteach.get(c, 0) + 1

    dist = 0
    last_place = "r"
    for c in ["r", "v", "b", "g", "y", "o"]:
        count = counteach.get(c, 0)
        if count == 0:
            continue
        dist += mapping[last_place][c]
        dist += (count - 1) * 6
        last_place = c
    return dist


def main() -> None:
    path = Path(sys.argv[1]) if len(sys.argv) > 1 else INPUT
    lines = parse(path)
    print(f"1: {p1(lines)}")
    print(f"2: {p2(lines)}")


if __name__ == "__main__":
    main()
