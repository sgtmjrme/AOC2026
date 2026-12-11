#!/usr/bin/env python3
import pdb
acc=2026
lines = []
with open('input','r') as f:
    for line in f.readlines():
        lines.append(line)
        exec(line)
print(acc)

def same(acc,s,t = True):
    res = False
    s = 'res = (' + s + ')'
    print(s)
    exec(s)
    return t == res

def opp(v,s):
    return same(v,s,False)

acc=2026
vals = set([2026])
total_lines = len(lines)
tmpAdd = 0
for i,line in enumerate(reversed(lines)):
    split = line.split()
    tmpInc = int(split[2]) if split[4][0] =='a' else int(split[4])
    tmpAdd += tmpAdd
    if not 'if' in line:
        continue
    #We have to do something
    if i%10 == 0: print(f'{i}/{total_lines}, set size {len(vals)}')
    tmp = set()
    for v in vals:
        tmpV = -(v + tmpAdd)
        if opp(v,''.join(split[6:9])): tmp.add(v)
        if same(tmpV,''.join(split[6:9])): tmp.add (tmpV)
    vals = tmp
    tmpAdd = 0
print(len(tmp))
