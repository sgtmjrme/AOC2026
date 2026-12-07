package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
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

type point struct {
	x, y int
}

func addEdge(adj map[int][]int, u, v int) {
	if !slices.Contains(adj[u], v) {
		adj[u] = append(adj[u], v)
	}
	if !slices.Contains(adj[v], u) {
		adj[v] = append(adj[v], u)
	}
}

func buildWall(adj map[int][]int, start, second int) []int {
	wall := []int{start, second}
	for len(adj[wall[len(wall)-1]]) != 2 {
		cur := wall[len(wall)-1]
		prev := wall[len(wall)-2]
		for _, nxt := range adj[cur] {
			if nxt != prev && len(adj[nxt]) <= 3 {
				wall = append(wall, nxt)
				break
			}
		}
	}
	return wall
}

func buildGrid(lines []string) [][]int {
	adj := make(map[int][]int, len(lines))
	for _, line := range lines {
		nodeStr, rest, ok := strings.Cut(line, "-")
		if !ok {
			continue
		}
		u, _ := strconv.Atoi(nodeStr)
		for _, vStr := range strings.Split(rest, ",") {
			v, _ := strconv.Atoi(vStr)
			addEdge(adj, u, v)
		}
	}

	var corners []int
	for node, nbrs := range adj {
		slices.Sort(nbrs)
		if len(nbrs) == 2 {
			corners = append(corners, node)
		}
	}
	slices.Sort(corners)

	n := int(math.Sqrt(float64(len(adj))))
	grid := make([][]int, n)
	for i := range grid {
		grid[i] = make([]int, n)
		for j := range grid[i] {
			grid[i][j] = -1
		}
	}

	// Top wall
	firstWall := buildWall(adj, corners[0], adj[corners[0]][0])
	copy(grid[0], firstWall)

	// Right wall
	topRight := grid[0][n-1]
	rightNext := adj[topRight][0]
	if rightNext == grid[0][n-2] {
		rightNext = adj[topRight][1]
	}
	secondWall := buildWall(adj, topRight, rightNext)
	for i, val := range secondWall {
		grid[i][n-1] = val
	}

	// Bottom wall
	bottomRight := grid[n-1][n-1]
	bottomNext := adj[bottomRight][0]
	if bottomNext == grid[n-2][n-1] {
		bottomNext = adj[bottomRight][1]
	}
	thirdWall := buildWall(adj, bottomRight, bottomNext)
	for i, val := range thirdWall {
		grid[n-1][n-1-i] = val
	}

	// Left wall
	fourthWall := buildWall(adj, corners[0], adj[corners[0]][1])
	for i, val := range fourthWall {
		grid[i][0] = val
	}

	// Fill interior row by row from top to bottom.
	for i := 0; i < n-2; i++ {
		for j := 1; j < n-1; j++ {
			cur := grid[i][j]
			left := grid[i][j-1]
			right := grid[i][j+1]
			up := -1
			if i > 0 {
				up = grid[i-1][j]
			}
			for _, nbr := range adj[cur] {
				if nbr != left && nbr != right && nbr != up {
					grid[i+1][j] = nbr
					break
				}
			}
		}
	}

	return grid
}

func p1(lines []string) int {
	grid := buildGrid(lines)
	mid := len(grid) / 2
	return grid[mid][mid]
}

func rotate90(c, p point) point {
	return point{c.x + (p.y - c.y), c.y - (p.x - c.x)}
}

func flipX(c, p point) point {
	return point{2*c.x - p.x, p.y}
}

func p2(lines []string) string {
	grid := buildGrid(lines)

	var p1Pt, p2Pt, p3Pt, p2026Pt point
	var found1, found2, found3, found2026 bool
	for i, row := range grid {
		for j, val := range row {
			switch val {
			case 1:
				p1Pt, found1 = point{i, j}, true
			case 2:
				p2Pt, found2 = point{i, j}, true
			case 3:
				p3Pt, found3 = point{i, j}, true
			case 2026:
				p2026Pt, found2026 = point{i, j}, true
			}
		}
	}
	if !found1 || !found2 || !found3 || !found2026 {
		return ""
	}

	target1 := point{47, 30}
	target2 := point{29, 59}
	target3 := point{56, 35}

	dx := target1.x - p1Pt.x
	dy := target1.y - p1Pt.y
	p1Pt = target1
	p2Pt = point{p2Pt.x + dx, p2Pt.y + dy}
	p3Pt = point{p3Pt.x + dx, p3Pt.y + dy}
	p2026Pt = point{p2026Pt.x + dx, p2026Pt.y + dy}

	for flip := 0; flip < 2; flip++ {
		for rot := 0; rot < 4; rot++ {
			if p2Pt == target2 && p3Pt == target3 {
				return fmt.Sprintf("%d - %d", p2026Pt.x, p2026Pt.y)
			}
			p2Pt = rotate90(p1Pt, p2Pt)
			p3Pt = rotate90(p1Pt, p3Pt)
			p2026Pt = rotate90(p1Pt, p2026Pt)
		}
		p2Pt = flipX(p1Pt, p2Pt)
		p3Pt = flipX(p1Pt, p3Pt)
		p2026Pt = flipX(p1Pt, p2026Pt)
	}

	return ""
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
	fmt.Printf("2: %s\n", p2(lines))
}
