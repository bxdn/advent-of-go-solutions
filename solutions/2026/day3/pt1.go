package day3

import (
	"advent-of-go/utils"
	"strconv"
)

func Pt1() utils.Solution {
	return utils.Solution{
		Year:       2026,
		Day:        3,
		Part:       1,
		Calculator: pt1,
	}
}

func pt1(input string) (string, error) {
	squares := 0
	treeCoords, treeCoordsMap := getTreeCoords(input)
	for y1, row := range treeCoords {
		for i, x1 := range row {
			for _, x2 := range row[i+1:] {
				y2 := y1 + (x2 - x1)
				p1 := utils.Point{X: x1, Y: y2}
				p2 := utils.Point{X: x2, Y: y2}
				if treeCoordsMap[p1] && treeCoordsMap[p2] {
					squares++
				}
			}
		}
	}
	return strconv.Itoa(squares), nil
}

func getTreeCoords(input string) ([][]int, map[utils.Point]bool) {
	grid := utils.GridFromString(input)
	width, height := grid.Dims()
	treeCoords := make([][]int, height)
	treeCoordsMap := map[utils.Point]bool{}
	for y := range height {
		row := []int{}
		for x := range width {
			p := utils.Point{X: x, Y: y}
			if grid.AtP(p).OrPanic("Grid lied about dimensions!") == '#' {
				row = append(row, x)
				treeCoordsMap[p] = true
			}
		}
		treeCoords[y] = row
	}
	return treeCoords, treeCoordsMap
}
