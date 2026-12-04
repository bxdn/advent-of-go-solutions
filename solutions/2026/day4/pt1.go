package day4

import (
	"advent-of-go/utils"
	"strconv"
)

func Pt1() utils.Solution {
	return utils.Solution{
		Year:       2026,
		Day:        4,
		Part:       1,
		Calculator: pt1,
	}
}

func pt1(input string) (string, error) {
	lines := utils.GetLines(input)
	total := 0
	for _, line := range lines {
		total += scoreLine(line)
	}
	return strconv.Itoa(total), nil
}

func scoreLine(line string) int {
	for i := range len(line) {
		if testCount(line, i+1) {
			return i + 1
		}
	}
	panic("Somehow the string itself does not match the pattern")
}

func testCount(line string, count int) bool {
	pattern := make([]rune, count)
	for i, char := range line {
		if char == '?' {
			continue
		}
		idx := i % count
		if pattern[idx] == 0 {
			pattern[idx] = char
		}
		if char != pattern[idx] {
			return false
		}
	}
	return true
}
