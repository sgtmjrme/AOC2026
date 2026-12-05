#!/usr/bin/env python3
from pathlib import Path

HERE = Path(__file__).resolve().parent
SAMPLE = HERE / "sample.txt"
INPUT = HERE / "input.txt"

class Button():
    def __init__(self,op):
        self.lable = op
        if op == 'bksp': 
            self.operation = lambda x: 0 if abs(x) < 10 else int(str(x)[0:-1])
        elif op == 'oct':
            self.operation = lambda x:  int(oct(x)[2:])
        elif op[0] == '*': 
            self.operation = lambda x: x * int(op[1])
        elif op[0] == '/':
            self.operation = lambda x: x // int(op[1])
        elif '-' in op: 
            self.operation = lambda x: int(str(x).replace(op[0],op[3]))
        else: 
            self.operation = lambda x: int(op) if x == 0 else int(str(x)+op)

    def press(self, in_val):
        return self.operation(in_val)

def parse(path: Path) -> Calculator:
    buttons = []
    text = path.read_text()
    texts = text.replace('[','').replace(']','').split()
    for text in texts:
        buttons.append(Button(text))
    return buttons

def pressButtons(buttons, cur_val: int, stop = 3) -> list[int]:
    if stop < 0: return set()
    seen = set([cur_val])
    for button in buttons:
        seen = seen.union(pressButtons(buttons,button.press(cur_val),stop-1))
    return seen

def p1(buttons: list[Button]) -> int:
    seen = set([0])
    seen = seen.union(pressButtons(buttons,0))
    return sum(seen)

def p2(buttons: list[Button]) -> int:
    seen = [0]
    cur = 0
    while cur < len(seen):
        for button in buttons:
            ret = button.press(seen[cur])
            if ret < 10000 and not ret in seen: seen.append(ret)
        cur += 1

    return sum(seen)


def main() -> None:
    buttons = parse(INPUT)
    print(f"1: {p1(buttons)}")
    print(f"2: {p2(buttons)}")


if __name__ == "__main__":
    main()
