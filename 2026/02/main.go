package main

import (
	"fmt"
	"os"

	"github.com/5aradise/aoc"
)

var distByPath = map[byte]map[byte]int{
	'r': {'r': 6, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5},
	'o': {'r': 5, 'o': 6, 'y': 1, 'g': 2, 'b': 3, 'v': 4},
	'y': {'r': 4, 'o': 5, 'y': 6, 'g': 1, 'b': 2, 'v': 3},
	'g': {'r': 3, 'o': 4, 'y': 5, 'g': 6, 'b': 1, 'v': 2},
	'b': {'r': 2, 'o': 3, 'y': 4, 'g': 5, 'b': 6, 'v': 1},
	'v': {'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6},
}

func main() {
	moves, err := os.ReadFile(aoc.InputFile)
	if err != nil {
		aoc.Panicf("read fule: %s", err)
	}

	dist := calcDist(moves)
	rdist := calcRearrangedDist(moves)

	fmt.Println(aoc.FormatAnswers(dist, rdist))
}

func calcDist(moves []byte) int {
	var dist int

	curr := byte('r')
	for _, to := range moves {
		dist += distByPath[curr][to]
		curr = to
	}

	return dist
}

func calcRearrangedDist(moves []byte) int {
	return len(moves)*6 - 5
}
