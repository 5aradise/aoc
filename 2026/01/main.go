package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"

	"github.com/5aradise/aoc"
)

func main() {
	f, err := os.Open(aoc.InputFile)
	if err != nil {
		aoc.Panicf("read file: %s", err)
	}
	defer f.Close()

	ids, err := input(f)
	if err != nil {
		aoc.Panicf("get input: %s", err)
	}

	count := countIDs(ids)
	tmcIDs := threeMostCommonIDs(count)
	tlcIDs := threeLeastCommonIDs(count)

	fmt.Println(aoc.FormatAnswers(
		aoc.Mul(tmcIDs[:]), aoc.Mul(tlcIDs[:])))
}

func input(r io.Reader) ([]int, error) {
	var ids []int

	sc := bufio.NewScanner(r)
	for sc.Scan() {
		id, err := strconv.Atoi(sc.Text())
		if err != nil {
			return nil, fmt.Errorf("convert id: %w", err)
		}
		ids = append(ids, id)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("scan: %w", err)
	}

	return ids, nil
}

func countIDs(ids []int) map[int]int {
	count := make(map[int]int)
	for _, id := range ids {
		count[id]++
	}
	return count
}

func threeMostCommonIDs(counts map[int]int) [3]int {
	var mcID [3][2]int
	for id, count := range counts {
		if count > mcID[0][1] {
			copy(mcID[1:], mcID[0:])
			mcID[0] = [2]int{id, count}
		} else if count > mcID[1][1] {
			copy(mcID[2:], mcID[1:])
			mcID[1] = [2]int{id, count}
		} else if count > mcID[2][1] {
			mcID[2] = [2]int{id, count}
		}
	}
	return [3]int{mcID[0][0], mcID[1][0], mcID[2][0]}
}

func threeLeastCommonIDs(counts map[int]int) [3]int {
	mcID := [3][2]int{
		{0, math.MaxInt},
		{0, math.MaxInt},
		{0, math.MaxInt},
	}
	for id, count := range counts {
		if count < mcID[0][1] {
			copy(mcID[1:], mcID[0:])
			mcID[0] = [2]int{id, count}
		} else if count < mcID[1][1] {
			copy(mcID[2:], mcID[1:])
			mcID[1] = [2]int{id, count}
		} else if count < mcID[2][1] {
			mcID[2] = [2]int{id, count}
		}
	}
	return [3]int{mcID[0][0], mcID[1][0], mcID[2][0]}
}
