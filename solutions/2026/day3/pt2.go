package day3

import (
	"advent-of-go/utils"
	"slices"
	"strconv"
)

func Pt2() utils.Solution {
	return utils.Solution{
		Year:       2026,
		Day:        3,
		Part:       2,
		Calculator: pt2,
	}
}

type square [4]utils.Point

func pt2(input string) (string, error) {
	squares := map[square]bool{}
	treeCoordsMap := getTreeCoords2(input)
	for p1 := range treeCoordsMap {
		for p2 := range treeCoordsMap {
			if p1 == p2 {
				continue
			}
			dy, dx := p2.Y-p1.Y, p2.X-p1.X
			p3 := utils.Point{X: p1.X - dy, Y: p1.Y + dx}
			p4 := utils.Point{X: p2.X - dy, Y: p2.Y + dx}
			if treeCoordsMap[p3] && treeCoordsMap[p4] {
				squares[sortSquare([]utils.Point{p1, p2, p3, p4})] = true
			}

			p3 = utils.Point{X: p1.X + dy, Y: p1.Y - dx}
			p4 = utils.Point{X: p2.X + dy, Y: p2.Y - dx}
			if treeCoordsMap[p3] && treeCoordsMap[p4] {
				squares[sortSquare([]utils.Point{p1, p2, p3, p4})] = true
			}
		}
	}
	return strconv.Itoa(len(squares)), nil
}

func sortSquare(sq []utils.Point) square {
	slices.SortFunc(sq, func(p1, p2 utils.Point) int {
		if p1.X == p2.X {
			return p1.Y - p2.Y
		}
		return p1.X - p2.X
	})
	return [4]utils.Point{sq[0], sq[1], sq[2], sq[3]}
}

func getTreeCoords2(input string) map[utils.Point]bool {
	grid := utils.GridFromString(input)
	width, height := grid.Dims()
	treeCoordsMap := map[utils.Point]bool{}
	for y := range height {
		for x := range width {
			p := utils.Point{X: x, Y: y}
			if grid.AtP(p).OrPanic("Grid lied about dimensions!") == '#' {
				treeCoordsMap[p] = true
			}
		}
	}
	return treeCoordsMap
}
