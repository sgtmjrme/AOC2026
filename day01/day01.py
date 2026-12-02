#!/usr/bin/env python3
from pathlib import Path

HERE = Path(__file__).resolve().parent
SAMPLE = HERE / "sample.txt"
INPUT = HERE / "input.txt"


def parse(path: Path) -> list[str]:
    return path.read_text().splitlines()


def p1(lines: list[str], highest=True) -> int:
    vals = {}
    for line in lines:
        line = int(line.strip())
        vals[line] = vals.get(line,0) + 1
    top3 = [(-1,-1),(-1,-1),(-1,-1)] if  highest else [(99999,99999),(99999,99999),(99999,99999)]
    for val,valnum in vals.items():
        for num in [0,1,2]:
            if top3[num][1] > valnum if highest else top3[num][1] < valnum:
                if num == 0: break
                else: top3[num-1] = (val,valnum);break
            if num == 0: continue
            top3[num-1]=top3[num]
        else:
            top3[num] = (val,valnum)

    return top3[0][0] *  top3[1][0] * top3[2][0]


def p2(lines: list[str]) -> int:
    return p1(lines,False)


def main() -> None:
    lines = parse(INPUT)
    print(f"1: {p1(lines)}")
    print(f"2: {p2(lines)}")


if __name__ == "__main__":
    main()
