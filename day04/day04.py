#!/usr/bin/env python3
from pathlib import Path
from math import ceil

HERE = Path(__file__).resolve().parent
SAMPLE = HERE / "sample.txt"
INPUT = HERE / "input.txt"


def parse(path: Path) -> list[str]:
    return path.read_text().splitlines()


def p1(lines: list[str]) -> int:
    out = 0
    for line in lines:
        lineLen = len(line)
        for howLong in range(1,len(line)):
            isOK = True
            for iterator in range(howLong):
                firstChar = None
                for numSection in range(ceil(len(line)/howLong)):
                    newPos = howLong * numSection + iterator
                    if newPos >= lineLen: continue
                    if firstChar == None and line[newPos] != '?': firstChar = line[newPos]
                    if firstChar != line[newPos] and line[newPos] != '?':
                        isOK = False
                        break
                if not isOK: break #Invalid
            else:
                out += howLong;break
        else:
            #No submatches possible, but we still have to use it. 
            out += len(line)
    return out


def p2(lines: list[str]) -> int:
    return p1([''.join(line.strip() for line in lines)])


def main() -> None:
    lines = parse(INPUT)
    print(f"1: {p1(lines)}")
    print(f"2: {p2(lines)}")


if __name__ == "__main__":
    main()
