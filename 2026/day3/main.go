package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func readData() ([]string, error) {
	data, err := os.ReadFile(filepath.Join(".", "data.txt"))
	if err != nil {
		return nil, err
	}

	return strings.Split(strings.TrimSpace(string(data)), "\n"), nil
}

func main() {
	data, err := readData()
	if err != nil {
		fmt.Println("Get rekt:", err)
		return
	}

	fmt.Println("===AoC 2026 - Day 3===")

	grid := make([][]string, len(data))
	for i, line := range data {
		grid[i] = strings.Split(line, "")
	}

	star1 := part1(grid)
	fmt.Println("Part 1: ", star1)

	star2 := part2(grid)
	fmt.Println("Part 2: ", star2)
}

func part1(grid [][]string) int {

	allTrees := make([][]bool, len(grid))

	for r := range grid {
		allTrees[r] = make([]bool, len(grid[r]))
		for c := range grid[r] {
			allTrees[r][c] = grid[r][c] == "#"
		}
	}

	isTree := func(r, c int) bool {
		return r >= 0 &&
			r < len(allTrees) &&
			c >= 0 && c < len(allTrees[r]) &&
			allTrees[r][c]
	}

	squares := 0

	for row := range allTrees {
		for col := range allTrees[row] {
			for side := 1; side < len(grid); side++ {

				// needed corners for square
				corners := [][2]int{
					{row, col},
					{row, col + side},
					{row + side, col},
					{row + side, col + side},
				}

				// check if corners exist on the map
				if isTree(corners[0][0], corners[0][1]) &&
					isTree(corners[1][0], corners[1][1]) &&
					isTree(corners[2][0], corners[2][1]) &&
					isTree(corners[3][0], corners[3][1]) {
					squares++
				}
			}
		}
	}

	return squares
}

func part2(grid [][]string) int {

	allTrees := make([][]bool, len(grid))

	for r := range grid {
		allTrees[r] = make([]bool, len(grid[r]))
		for c := range grid[r] {
			allTrees[r][c] = grid[r][c] == "#"
		}
	}

	visitedSquares := make(map[string]struct{})

	for row := range allTrees {
		for col := range allTrees[row] {

			// needed corners for square (dr, dc) & (-dc, dr)
			for dr := -len(allTrees); dr <= len(allTrees); dr++ {
				for dc := -len(allTrees); dc <= len(allTrees); dc++ {

					if dr == 0 && dc == 0 {
						continue
					}

					// start top-left then right down
					if dc < 0 || (dc == 0 && dr < 0) {
						continue
					}

					for _, side := range []int{1, -1} {
						corners := getCorners(row, col, dr, dc, side)
						if areTrees(allTrees, corners, isTree) {
							visitedSquares[squareKey(corners)] = struct{}{}
						}
					}
				}
			}
		}
	}

	return len(visitedSquares)
}

type Coords struct {
	r, c int
}

func areTrees(allTrees [][]bool, corners [4]Coords, isTree func([][]bool, int, int) bool) bool {
	for _, p := range corners {
		if !isTree(allTrees, p.r, p.c) {
			return false
		}
	}
	return true
}

func isTree(allTrees [][]bool, r, c int) bool {
	return r >= 0 &&
		r < len(allTrees) &&
		c >= 0 && c < len(allTrees[r]) &&
		allTrees[r][c]
}

// (dr, dc) -> (-dc, dr)*side for square
func getCorners(row, col, dr, dc, side int) [4]Coords {
	a := Coords{row, col}
	b := Coords{row + dr, col + dc}
	c := Coords{row - dc*side, col + dr*side}
	d := Coords{b.r - dc*side, b.c + dr*side}
	return [4]Coords{a, b, c, d}
}

func squareKey(corners [4]Coords) string {
	coordsList := make([]Coords, 4)
	copy(coordsList, corners[:])

	// normalise corners order
	sort.Slice(coordsList, func(a, b int) bool {
		if coordsList[a].r != coordsList[b].r {
			return coordsList[a].r < coordsList[b].r
		}
		return coordsList[a].c < coordsList[b].c
	})

	return fmt.Sprintf(
		"%d_%d|%d_%d|%d_%d|%d_%d",
		coordsList[0].r, coordsList[0].c,
		coordsList[1].r, coordsList[1].c,
		coordsList[2].r, coordsList[2].c,
		coordsList[3].r, coordsList[3].c,
	)
}
