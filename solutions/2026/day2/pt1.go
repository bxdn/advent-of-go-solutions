package day2

import (
	"advent-of-go/utils"
	"strconv"
)

func Pt1() utils.Solution {
	return utils.Solution{
		Year:       2026,
		Day:        2,
		Part:       1,
		Calculator: pt1,
	}
}

var vals = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func pt1(input string) (string, error) {
	lastVal, total := 0, 0
	for _, run := range input {
		curVal := vals[run]
		if lastVal < curVal {
			total += curVal - lastVal
		} else {
			total += 6 - (lastVal - curVal)
		}
		lastVal = curVal
	}
	return strconv.Itoa(total), nil
}
