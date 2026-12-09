#!/usr/bin/env python3
from pathlib import Path
from math import sqrt,ceil

HERE = Path(__file__).resolve().parent
SAMPLE = HERE / "sample.txt"
INPUT = HERE / "input.txt"

def parse(path: Path) -> list[str]:
    return (y[1].strip() for y in [x.split(':') for x in path.read_text().splitlines()])
    
def gen_string(seed,steps):
    for step in range(steps + 1):
        seed += ''.join(reversed(seed[step:2*step+1]))
        step += 1
    return seed

def p1(seed,start,length) -> str:
    orig_seed_length = len(seed)
    chars_to_generate = start + length - orig_seed_length #How many characters I'd have to generate all at the end
    steps_needed = ceil((1+sqrt((2*chars_to_generate)*4 + 1))/2) #How many steps it would take to generate that many characters
    chars_to_allow_steps_needed = steps_needed + steps_needed - orig_seed_length # So how many characters do I need to be able to generate that many steps?
    actual_generation_steps = ceil((1+sqrt((2*chars_to_allow_steps_needed)*4+1))/2) # and how many steps does THAT take?
    seed = gen_string(seed,actual_generation_steps) # Ok, at this point I know how much I need to generate, so do so.  
    if len(seed) >= start + length: return seed[start-1:start-1+length] # Stop gap - if I have enough to just immediately answer, do so.  
    #I don't have enough with what was generated (so it's large).  Find out where I need to start, how much I have to have as buffer from the end, and then pull the values
    start_pos = steps_needed - 1 
    buffer_at_end = ((steps_needed * (steps_needed - 1) // 2 +  orig_seed_length) - (start + length) + 1)
    start_seq = buffer_at_end # This is an offset for the first value I actually want
    out_str = ''
    loop = 0
    while len(out_str) < length:
        out_str += seed[start_seq + start_pos - 1]
        start_seq += 1
        if start_seq >= start_pos: 
            start_pos -= 1
            start_seq = 0
        loop += 1
    return out_str[::-1] #The generation is the string backwards - fix that here.  

def main() -> None:
    seed, start,length = parse(INPUT)
    start = int(start);length = int(length)
    print(f"1: {p1(seed,start,length)}")
    print(f"2: {p1(seed,start + 100000000000000,length)}")

if __name__ == "__main__":
    main()
