package day6

import (
	"advent-of-go/utils"
	"strings"
)

func Pt1() utils.Solution {
	return utils.Solution{
		Year:       2026,
		Day:        6,
		Part:       1,
		Calculator: pt1,
	}
}

func pt1(input string) (string, error) {
	graph := parseGraph(input)
	corner := getCorner(graph)
	next := getNext(corner, graph, "")
	steps := 1
	visited := map[string]bool{}
	grid := utils.NewInfGrid[string]()
}

func isCorner(node string, graph map[string][]string) bool {
	return len(graph[node]) == 2
}

func getCorner(graph map[string][]string) string {
	for node := range graph {
		if len(graph[node]) == 2 {
			return node
		}
	}
	panic("No corners detected!")
}

func getNext(from string, graph map[string][]string, except string) string {
	for _, next := range graph[from] {
		if except == next {
			continue
		}
		if len(graph[next]) < 4 {
			return next
		}
	}
	panic("Non-edge node passed in")
}

func score(from string, graph map[string][]string) int {
	q := graph[from]
	if len(q) < 4 {
		return 0
	}
	steps := 1
	visited := map[string]bool{from: true}
	for {
		nextQ := []string{}
		for _, next := range q {
			visited[next] = true
			toAppend := graph[next]
			if len(toAppend) < 4 {
				return steps
			}
			for _, node := range toAppend {
				if !visited[node] {
					nextQ = append(nextQ, node)
				}
			}
		}
		steps++
		q = nextQ
	}
}

func parseGraph(input string) map[string][]string {
	toRet := map[string][]string{}
	for _, line := range utils.GetLines(input) {
		toks := strings.Split(line, "-")
		from := toks[0]
		for _, to := range strings.Split(toks[1], ",") {
			toRet[from] = append(toRet[from], to)
			toRet[to] = append(toRet[to], from)
		}
	}
	return toRet
}
