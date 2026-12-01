package day_01

import (
	"aoc-2026/input"
	"fmt"
	"log/slog"
	"os"
	"sort"
)

func Solve() {
	body, err := input.Call("1", os.Getenv("AOC_SESSION"))
	if err != nil {
		slog.Error("failed calling aoc", "error", err)
	}

	in, err := input.ParseInts(body)
	if err != nil {
		slog.Error("failed parsing puzzle input", "error", err)
	}

	m := make(map[int]int)
	for _, i := range in {
		m[i] = m[i] + 1
	}

	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return m[keys[i]] > m[keys[j]]
	})

	fResult := keys[0] * keys[1] * keys[2]
	sResult := keys[len(keys)-1] * keys[len(keys)-2] * keys[len(keys)-3]

	fmt.Println("First Result:", fResult, "Second Result:", sResult)
}
