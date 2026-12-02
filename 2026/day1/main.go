package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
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

	fmt.Println("===AoC 2026 - Day 1===")

	star1 := part1(data)
	fmt.Println("Part 1: ", star1)

	star2 := part1(data, true)
	fmt.Println("Part 2: ", star2)
}

func part1(data []string, ascending ...bool) int {
	isAsc := false // most common by default
	if len(ascending) > 0 {
		isAsc = ascending[0]
	}

	hash := make(map[string]int)
	for _, row := range data {
		hash[row]++
	}

	keys := slices.Collect(maps.Keys(hash))
	sort.Slice(keys, func(i, j int) bool {
		if isAsc {
			return hash[keys[i]] < hash[keys[j]]
		}
		return hash[keys[i]] > hash[keys[j]]
	})

	product := 1
	for i := range 3 {
		keyNumber, _ := strconv.Atoi(keys[i])
		product *= keyNumber
	}

	return product
}
