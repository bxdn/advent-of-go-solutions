package day5

import (
	"advent-of-go/utils"
	"regexp"
	"strconv"
	"strings"
)

func Pt1() utils.Solution {
	return utils.Solution{
		Year:       2026,
		Day:        5,
		Part:       1,
		Calculator: pt1,
	}
}

var pat = regexp.MustCompile(`\[([^\]]*)\]`)

func pt1(input string) (string, error) {
	insts := parseInstructions(input)
	results := map[int]bool{}
	for _, inst1 := range insts {
		for _, inst2 := range insts {
			for _, inst3 := range insts {
				inpt := 0
				inpt = runInst(inpt, inst1)
				inpt = runInst(inpt, inst2)
				inpt = runInst(inpt, inst3)
				results[inpt] = true
			}
		}
	}
	total := 0
	for k := range results {
		total += k
	}
	return strconv.Itoa(total), nil
}

func runInst(inpt int, instruction string) int {
	if instruction == "bksp" {
		numstr := strconv.Itoa(inpt)
		numstr = numstr[:len(numstr)-1]
		if numstr == "" {
			numstr = "0"
		}
		return utils.Unpack(strconv.Atoi(numstr))
	} else if instruction == "oct" {
		octalInt := utils.Unpack(strconv.Atoi(strconv.FormatInt(int64(inpt), 8)))
		return octalInt
	} else if strings.HasPrefix(instruction, "/") {
		numStr, _ := strings.CutPrefix(instruction, "/")
		num := utils.Unpack(strconv.Atoi(numStr))
		return inpt / num
	} else if strings.HasPrefix(instruction, "*") {
		numStr, _ := strings.CutPrefix(instruction, "*")
		num := utils.Unpack(strconv.Atoi(numStr))
		return inpt * num
	} else if len(strings.Split(instruction, "->")) == 2 {
		toks := strings.Split(instruction, "->")
		inptStr := strconv.Itoa(inpt)
		replaced := strings.Replace(inptStr, toks[0], toks[1], -1)
		inpt = utils.Unpack(strconv.Atoi(replaced))
		return inpt
	} else {
		inptstr := strconv.Itoa(inpt)
		if inptstr == "0" {
			inptstr = ""
		}
		inptstr += instruction
		inpt = utils.Unpack(strconv.Atoi(inptstr))
		return inpt
	}
}

func parseInstructions(input string) []string {
	matches := pat.FindAllStringSubmatch(input, -1)
	instructions := make([]string, len(matches))
	for i, match := range matches {
		instructions[i] = match[1]
	}
	return instructions
}
