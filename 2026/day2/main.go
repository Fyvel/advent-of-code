package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func readData() (string, error) {
	data, err := os.ReadFile(filepath.Join(".", "data.txt"))
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func main() {
	data, err := readData()
	if err != nil {
		fmt.Println("Get rekt:", err)
		return
	}

	fmt.Println("===AoC 2026 - Day 2===")

	// star1 := part1("roygbv", data)
	// fmt.Println("Part 1: ", star1)

	star2 := part2("roygbv", data)
	fmt.Println("Part 2: ", star2)
}

func generateVectors(pattern string) map[string]int {
	vectors := make(map[string]int)
	n := len(pattern)

	for i := range n {
		for offset := 1; offset <= n; offset++ {
			targetIdx := (i + offset) % n
			key := string(pattern[i]) + string(pattern[targetIdx])
			vectors[key] = offset
		}
	}

	return vectors
}

func part1(pattern string, program string) int {
	programArr := strings.Split(program, "")
	vectors := generateVectors(pattern)

	start := string(pattern[0])
	sum := 0

	for _, cursor := range programArr {
		vector := start + cursor
		// fmt.Printf("\033[2K\r%s", renderRow(pattern, start, cursor))
		sum += vectors[vector]
		start = cursor
	}
	// fmt.Println()
	return sum
}

func renderRow(pattern, filled, cursor string) string {
	colours := map[byte]string{
		'r': "\033[41m",
		'o': "\033[48;5;208m",
		'y': "\033[43m",
		'g': "\033[42m",
		'b': "\033[44m",
		'v': "\033[45m",
	}
	const reset = "\033[0m"

	var row strings.Builder
	for i := range pattern {
		value := pattern[i]
		cell := "     "
		if string(value) == cursor && cursor != filled {
			cell = "[ * ]"
		}

		row.WriteString(colours[value])
		row.WriteString(cell)
		row.WriteString(reset)
	}
	time.Sleep(50 * time.Millisecond)

	return row.String()
}

func part2(pattern string, program string) int {
	vectors := generateVectors(pattern)

	// r -> v -> b -> g -> y -> o
	sorted := sortVectors(vectors)
	// fmt.Println(sorted)

	reprogrammed := arrange(program, sorted)
	fmt.Println(reprogrammed)

	score := part1("roygbv", reprogrammed)

	return score
}

type Pair struct {
	Key   string
	Value int
}

func sortVectors(vectors map[string]int) []Pair {
	order := map[byte]int{'r': 0, 'v': 1, 'b': 2, 'g': 3, 'y': 4, 'o': 5}

	var sorted []Pair
	for k, v := range vectors {
		sorted = append(sorted, Pair{k, v})
	}

	sort.Slice(sorted, func(a, b int) bool {
		distA, distB := sorted[a], sorted[b]

		// group 6s and 5s
		if distA.Value == 6 {
			distA.Value = 5
		}

		if distB.Value == 6 {
			distB.Value = 5
		}

		if distA.Value != distB.Value {
			return distA.Value > distB.Value
		}

		// next further colour
		if distA.Key[0] != distB.Key[0] {
			return order[distA.Key[0]] < order[distB.Key[0]]
		}
		if distA.Key[1] != distB.Key[1] {
			return order[distA.Key[1]] < order[distB.Key[1]]
		}

		return distA.Key < distB.Key
	})
	return sorted
}

func arrange(pattern string, sortedPairs []Pair) string {
	// Count available colours
	var stock [256]int
	for i := 0; i < len(pattern); i++ {
		stock[pattern[i]]++
	}

	// Consume highest-priority pairs
	var sb strings.Builder
	sb.Grow(len(pattern))

	for _, pair := range sortedPairs {
		colour1, colour2 := pair.Key[0], pair.Key[1]
		for {
			if colour1 == colour2 {
				if stock[colour1] < 2 {
					break
				}
				stock[colour1] -= 2
			} else {
				if stock[colour1] < 1 || stock[colour2] < 1 {
					break
				}
				stock[colour1]--
				stock[colour2]--
			}
			sb.WriteString(pair.Key)
		}
	}

	for colour, count := range stock {
		if count > 0 {
			sb.WriteByte(byte(colour))
		}
	}

	result := sb.String()
	if len(result) == 0 {
		return ""
	}

	return result
}
