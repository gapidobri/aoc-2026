package main

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/gapidobri/aoc-2026/util"
)

func main() {
	part1()
	part2()
}

func part1() {
	input := util.ReadFile()

	idMap := map[string]uint{}
	for v := range strings.SplitSeq(input, "\n") {
		idMap[v]++
	}

	keys := slices.Collect(maps.Keys(idMap))

	sort.Slice(keys, func(i, j int) bool {
		return idMap[keys[i]] > idMap[keys[j]]
	})

	mult := 1
	for i := 0; i < 3; i++ {
		intval, _ := strconv.Atoi(keys[i])
		mult *= intval
	}

	fmt.Println(mult)
}

func part2() {
	input := util.ReadFile()

	idMap := map[string]uint{}
	for v := range strings.SplitSeq(input, "\n") {
		idMap[v]++
	}

	keys := slices.Collect(maps.Keys(idMap))

	sort.Slice(keys, func(i, j int) bool {
		return idMap[keys[i]] < idMap[keys[j]]
	})

	mult := 1
	for i := 0; i < 3; i++ {
		intval, _ := strconv.Atoi(keys[i])
		mult *= intval
	}

	fmt.Println(mult)
}
