#!/usr/bin/env python3
from pathlib import Path
from math import sqrt,ceil
import pdb

HERE = Path(__file__).resolve().parent
SAMPLE = HERE / "sample.txt"
INPUT = HERE / "input.txt"

def parse(path: Path) -> tuple[dict[int,set[int]],list[int],list[int]]:
    out: dict[int,set[int]] = {}
    lines = path.read_text().splitlines()
    for line in lines:
        split = line.replace('-',',').split(',')
        if not split[0] in out: out[split[0]] = set()
        for val in split[1:]:
            out[split[0]].add(val)
            if not val in out: out[val] = set([split[0]])
            else: out[val].add(split[0])

    corners = [x for x in out if len(out[x]) == 2]
    edges = [x for x in out if len(out[x]) == 3]
    #Convert out to lists because this is freaking annoying me
    real_out = {}
    for val in out:
        real_out[val] = list(out[val])
    return real_out, corners, edges, out

def p1(grid: list[int,list[int]]) -> int:
    pos = len(grid)//2
    return grid[pos][pos]

def rotate90(cx,cy,px,py):
    return cx+(py-cy),cy-(px-cx)

def flipx(cx,cy,px,py):
    return 2*cx-px,py

def flipy(cx,cy,px,py):
    return px,2*cy-py

def complete(x1,y1,x2,y2,x3,y3,p1x,p1y,p2x,p2y,p3x,p3y):
    return x1 == p1x and y1 == p1y and x2 == p2x and y2 == p2y and x3 == p3x and y3 == p3y

def p2(grid: list[list[int]]) -> int:
    #First have to find coords for each
    x1 = y1 = x2 = y2 = x3 = y3 = x2026 = y2026 = -1
    for i in range(len(grid)):
        for j in range(len(grid[0])):
            if grid[i][j] == '1': x1 = i;y1 = j
            elif grid[i][j] == '2': x2 = i;y2 = j
            elif grid[i][j] == '3': x3 = i;y3 = j
            elif grid[i][j] == '2026': x2026 = i;y2026 = j
    #Translate all so that point 1 is in the correct location
    pos1_x = 47;pos1_y = 30
    pos2_x = 29;pos2_y = 59
    pos3_x = 56;pos3_y = 35
    movx = pos1_x - x1;movy = pos1_y - y1
    x1 += movx;x2 += movx;x3 += movx;x2026 += movx
    y1 += movy;y2 += movy;y3 += movy;y2026 += movy
    #And now pos1 is correct, let's fip/rotate until everything else matches, because I'm lazy and there are only a few combinations
    while not complete(x1,y1,x2,y2,x3,y3,pos1_x, pos1_y, pos2_x, pos2_y, pos3_x, pos3_y):
        #Each iteration will rotate 90 degrees, then flip back and forth to see if it matches
        for func in [rotate90,flipx,flipy,flipx,flipy]:
            x2,y2 = func(x1,y1,x2,y2)
            x3,y3 = func(x1,y1,x3,y3)
            x2026,y2026 = func(x1,y1,x2026,y2026)
            if complete(x1,y1,x2,y2,x3,y3,pos1_x, pos1_y, pos2_x, pos2_y, pos3_x, pos3_y): break

    return f'{x2026} - {y2026}'


def build_walls(connections: dict[int,list[int]], corners: list[int], edges: list[int], grid: list[list[int]], cur_used: list[int]):
    while cur_used[-1] not in corners:
        for val in connections[cur_used[-1]]:
            if val != cur_used[-2] and (val in edges or val in corners): 
                cur_used.append(val)
                break
    return cur_used

def get_neighbors(grid, pointx,pointy):
    grid_len = len(grid)
    neighbors = []
    for i in [[0,1],[1,0],[-1,0],[0,-1]]:
        newx = pointx + i[0]
        newy = pointy + i[1]
        if newx >= grid_len: continue
        if newy >= grid_len: continue
        if newx < 0: continue
        if newy < 0: continue
        if grid[newx][newy] == '-1': continue
        neighbors.append(grid[newx][newy])
    return neighbors

def make_map(connections: dict[int,list[int]], corners: list[int], edges: list[int], set_connections: dict[int,set[int]]):
    #Make the grid
    map_size = int(sqrt(len(connections.keys())))
    grid = []
    for i in range(map_size):
        grid.append(['-1'] * map_size)
    ##Add the first (upper) wall
    first_wall = build_walls( connections, corners, edges, grid, [corners[0], connections[corners[0]][0]])
    # and dump into the grid
    for i,val in enumerate(first_wall): grid[0][i] = val
    ##Add the second (right) wall
    second_wall_down = connections[grid[0][-1]][0] if not connections[grid[0][-1]][0] == grid[0][-2] else connections[grid[0][-1]][1]
    second_wall = build_walls(connections, corners, edges, grid, [grid[0][-1], second_wall_down])
    # and dump into the grid
    for i,val in enumerate(second_wall): grid[i][-1] = val
    ## Add the third (bottom) wall
    third_wall_left = connections[grid[-1][-1]][0] if not connections[grid[-1][-1]][0] == grid[-1][-2] else connections[grid[-1][-1]][1]
    third_wall = build_walls(connections, corners, edges, grid, [grid[-1][-1], third_wall_left])
    # and  dump into the grid
    for i,val in enumerate(third_wall): grid[-1][-1 - i] = val
    ##Add the fourth (left) wall
    fourth_wall_up = connections[corners[0]][1]
    fourth_wall = build_walls(connections, corners, edges, grid, [grid[0][0], fourth_wall_up])
    # and  dump into the grid
    for i,val in enumerate(fourth_wall): grid[i][0] = val
    ###### And now build out the rest
    for i in range(map_size - 2):
        for j in range(1, map_size - 1):
            neighbors = set(get_neighbors(grid, i, j))
            missing = set_connections[grid[i][j]] ^ neighbors
            (grid[i+1][j],) = missing
    return grid

def main() -> None:
    grid = make_map(*parse(INPUT))
    print(f"1: {p1(grid)}")
    print(f"2: {p2(grid)}")

if __name__ == "__main__":
    main()
