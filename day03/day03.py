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
