package main

import (
	"fmt"
	"strings"

	"github.com/gapidobri/aoc-2026/util"
)

func main() {
	part1()
	part2()
}

func part1() {
	grid := buildGrid()
	w := len(grid[0])
	h := len(grid)

	count := 0

	for y, row := range grid {
		for x, tree := range row {
			if !tree {
				continue
			}

			d := 1
			for {
				if x+d >= w || y+d >= h {
					break
				}
				if grid[y][x+d] && grid[y+d][x] && grid[y+d][x+d] {
					count++
				}
				d++
			}
		}
	}

	fmt.Println(count)
}

func part2() {
	grid := buildGrid()
	w := len(grid[0])
	h := len(grid)

	count := 0

	for y, row := range grid {
		for x, tree := range row {
			if !tree {
				continue
			}

			for dy := range h {
				for dx := 1; dx < w; dx++ {
					if dx == 0 && dy == 0 {
						continue
					}
					if oob(y+dy, h) || oob(x+dx, w) || oob(y+dx, h) || oob(x-dy, w) || oob(y+dy+dx, h) || oob(x+dx-dy, w) {
						break
					}

					if grid[y+dy][x+dx] && grid[y+dx][x-dy] && grid[y+dy+dx][x+dx-dy] {
						count++
					}
				}
			}
		}
	}

	fmt.Println(count)
}

func buildGrid() [][]bool {
	input := util.ReadFile()

	grid := [][]bool{}
	for y, row := range strings.Split(input, "\n") {
		grid = append(grid, []bool{})
		for _, cell := range row {
			grid[y] = append(grid[y], cell == '#')
		}
	}

	return grid
}

func oob(v int, s int) bool {
	return v < 0 || v >= s
}
