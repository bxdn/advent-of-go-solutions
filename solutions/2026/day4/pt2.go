package day4

import (
	"advent-of-go/utils"
	"strconv"
	"strings"
)

func Pt2() utils.Solution {
	return utils.Solution{
		Year:       2026,
		Day:        4,
		Part:       2,
		Calculator: pt2,
	}
}

func pt2(input string) (string, error) {
	input = strings.Join(utils.GetLines(input), "")
	return strconv.Itoa(scoreLine(input)), nil
}
