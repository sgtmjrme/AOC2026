#!/usr/bin/env python3
from pathlib import Path

HERE = Path(__file__).resolve().parent
SAMPLE = HERE / "sample.txt"
INPUT = HERE / "input.txt"


def parse(path: Path) -> dict[int,list[int]]:
    lines = path.read_text().splitlines()
    out = {}
    for i,line in enumerate(lines):
        out[i] = []
        for j,char in enumerate(line):
            if char == '.': continue
            elif char == '#': out[i].append(j)

    return out

def is_square(r1,c1,r2,c2,lines):
    #This assumes that r1c1 r2c2 are both the top points of the square, we need to find out if their other corners match
    distRow = r2-r1
    distCol = c2-c1
    linesLen = len(lines)
    if r2 + distCol >= linesLen: return False #Falls off the bottom
    if c1 - distRow < 0: return False #Falls off the left side
    if (c1-distRow) in lines[r1+distCol] and (c2-distRow) in lines[r2+distCol]: return True
    return False

def p1(lines: dict[int,list[int]],allow_diag = False) -> int:
    out = 0
    for row1 in lines.keys():
        for row2 in range(row1,len(lines)-1) if allow_diag else [row1]:
            for col1 in lines[row1]:
                for col2 in lines[row2]:
                    if col2 <= col1: continue
                    if is_square(row1,col1,row2,col2,lines): 
                        out += 1
    return out

def p2(lines: dict[int,list[int]]) -> int:
    return p1(lines,True)

def main() -> None:
    lines = parse(INPUT)
    print(f"1: {p1(lines)}")
    print(f"2: {p2(lines)}")


if __name__ == "__main__":
    main()
