package day_02

import (
	"aoc-2026/input"
	"fmt"
	"log/slog"
	"slices"
	"strings"
)

var order = []string{"r", "o", "y", "g", "b", "v"}
var waypoints = func() map[string]int {
	m := make(map[string]int, len(order))
	for i, s := range order {
		m[s] = i
	}
	return m
}()

func Solve() {
	body, err := input.Call("2")
	if err != nil {
		slog.Error("failed calling aoc", "error", err)
	}
	program := strings.Split(strings.TrimSpace(string(body)), "")

	fmt.Println("Distance:", getDistance(program))

	sortProgram(program)
	fmt.Println("Longer:", getDistance(program))
}

func getDistance(program []string) int {
	distance := 0
	currPos := 0
	for _, str := range program {
		newPos := waypoints[str]
		steps := (newPos-currPos-1+len(waypoints))%len(waypoints) + 1
		distance = distance + steps
		currPos = newPos
	}

	return distance
}

func sortProgram(program []string) {
	nP := len(program) - 1
	nO := len(order)
	y := 0

	for k := 0; k < nO; k++ {
		iO := (nO - k) % nO
		sO := order[iO]

		for iP, sP := range program {
			for nP-y >= iP && program[nP-y] == sO {
				y++
			}

			if nP-y <= iP {
				break
			}

			if sP == sO {
				p := program[nP-y]
				program[nP-y] = sP
				program[iP] = p
				y++
			}
		}
	}

	slices.Reverse(program)
}
