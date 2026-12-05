package day5

import (
	"advent-of-go/utils"
	"strconv"
)

func Pt2() utils.Solution {
	return utils.Solution{
		Year:       2026,
		Day:        5,
		Part:       2,
		Calculator: pt2,
	}
}

type state struct {
	inpt        int
	instruction string
}

func pt2(input string) (string, error) {
	insts := parseInstructions(input)
	q := make([]state, len(insts))
	for i, inst := range insts {
		q[i] = state{0, inst}
	}
	results := map[int]bool{}
	for len(q) > 0 {
		st := q[0]
		q = q[1:]
		res := runInst(st.inpt, st.instruction)
		if results[res] || res > 9999 {
			continue
		}
		results[res] = true
		for _, inst := range insts {
			q = append(q, state{res, inst})
		}
	}
	total := 0
	for k := range results {
		total += k
	}
	return strconv.Itoa(total), nil
}
