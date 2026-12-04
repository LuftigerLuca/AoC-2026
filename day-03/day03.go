package day_03

import (
	"aoc-2026/input"
	"fmt"
	"log/slog"
)

func Solve() {
	body, err := input.Call("3")
	if err != nil {
		slog.Error("failed calling aoc", "error", err)
	}
	forest := input.ParseForest(body)

	squares := 0
	dSquares := 0

	//iterate through rows
	for rowI, row := range forest {

		//iterate through trees
		for treeI, tree := range row {
			if tree == "." {
				continue
			}

			dist := 1
			//get distances to all following trees
			for i := treeI + 1; i < len(row); i++ {
				//continue when no tree
				if row[i] == "." {
					continue
				}

				//distance to next
				dist = i - treeI

				//overshoot protection
				if rowI+dist >= len(forest) || treeI+dist >= len(row) {
					continue
				}

				//check other two corners
				if forest[rowI+dist][treeI] != "." && forest[rowI+dist][treeI+dist] != "." {
					squares++
				}
			}

			distX := 1
			distY := 1
			//get distances to all following trees in both dimensions
			for iX := treeI + 1; iX < len(row); iX++ {
				for iY := rowI; iY < len(row); iY++ {
					//continue when no tree
					if forest[iY][iX] == "." {
						continue
					}

					//distances to next
					distX = iX - treeI
					distY = iY - rowI

					//overshoot protection
					if rowI+distX >= len(forest) || treeI-distY < 0 || iY+distX >= len(forest) || iX-distY < 0 {
						continue
					}

					if forest[rowI+distX][treeI-distY] != "." && forest[iY+distX][iX-distY] != "." {
						dSquares++
					}
				}
			}
		}
	}

	fmt.Println("Squares:", squares)
	fmt.Println("Dia. Squares:", dSquares)
}
