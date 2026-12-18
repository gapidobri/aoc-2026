package main

import (
	"fmt"

	"github.com/gapidobri/aoc-2026/util"
)

var w = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

var iw = "roygbv"

func main() {
	// part1()
	part2()
}

func part1() {
	input := util.ReadFile()
	prev := 'r'
	var sum int
	for _, r := range input {
		sum += dist(prev, r)
		prev = r
	}

	fmt.Println(sum)
}

func part2() {
	input := util.ReadFile()

	wMap := map[rune]uint{}
	for _, r := range input {
		wMap[r]++
	}

	prev := 'r'
	curr := 'r'
	var sum int
	for len(wMap) > 0 {
		c := wMap[curr]
		if c > 0 {
			sum += dist(prev, curr)
			prev = curr
			wMap[curr]--
			if c == 1 {
				delete(wMap, curr)
			}
			continue
		}
		newi := w[curr] - 1
		if newi < 0 {
			newi = len(w) - 1
		}
		curr = rune(iw[newi])
	}

	fmt.Println(sum)
}

func dist(from rune, to rune) int {
	l := len(w)
	d := w[to] - w[from]
	if d == 0 {
		d = l
	} else if d < 0 {
		d = l + d
	}
	return d
}
