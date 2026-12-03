package day1

import (
	"advent-of-go/utils"
	"fmt"
	"slices"
	"strconv"
)

func Pt1() utils.Solution {
	return utils.Solution{
		Year:       2026,
		Day:        1,
		Part:       1,
		Calculator: pt1,
	}
}

type idFreqPair struct {
	id   string
	freq int
}

func pt1(input string) (string, error) {
	toks := utils.GetLines(input)
	freqs := map[string]int{}
	for _, num := range toks {
		freqs[num]++
	}
	freqPairs := []idFreqPair{}
	for k, v := range freqs {
		freqPairs = append(freqPairs, idFreqPair{k, v})
	}
	slices.SortFunc(freqPairs, func(pair1, pair2 idFreqPair) int {
		return pair2.freq - pair1.freq
	})
	labels := make([]string, 3)
	labels[0] = freqPairs[0].id
	labels[1] = freqPairs[1].id
	labels[2] = freqPairs[2].id
	if vals, e := utils.StringsToInts(labels); e != nil {
		return "", fmt.Errorf("Error converting labels to ints: %w", e)
	} else {
		return strconv.Itoa(vals[0] * vals[1] * vals[2]), nil
	}
}
