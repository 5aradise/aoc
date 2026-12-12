package main

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/5aradise/aoc"
)

type action interface {
	do(int) int
}

type add struct {
	num int
}

func (a add) do(i int) int {
	return i*10 + a.num
}

type mul struct {
	num int
}

func (m mul) do(i int) int {
	return i * m.num
}

type div struct {
	num int
}

func (d div) do(i int) int {
	return i / d.num
}

type repl struct {
	old, new int
}

func (r repl) do(i int) int {
	if i == 0 {
		if i == r.old {
			i = r.new
		}
		return i
	}

	var (
		res = 0
		dig = 0
		mul = 1
	)
	for i > 0 {
		i, dig = i/10, i%10
		if dig == r.old {
			dig = r.new
		}
		res += dig * mul
		mul *= 10
	}
	return res
}

type oct struct{}

func (o oct) do(i int) int {
	var (
		res = 0
		dig = 0
		mul = 1
	)
	for i > 0 {
		i, dig = i/8, i%8
		res += dig * mul
		mul *= 10
	}
	return res
}

type bksp struct{}

func (b bksp) do(i int) int {
	return i / 10
}

func parseAction(s string) (action, error) {
	if len(s) < 3 || s[0] != '[' || s[len(s)-1] != ']' {
		return nil, errors.New("invalid format: string must starts with '[' and ends with ']'")
	}
	s = s[1 : len(s)-1]

	switch s[0] {
	case '*':
		n, err := strconv.Atoi(s[1:])
		if err != nil {
			return nil, fmt.Errorf("invalid multiplie number: %w", err)
		}
		return mul{n}, nil

	case '/':
		n, err := strconv.Atoi(s[1:])
		if err != nil {
			return nil, fmt.Errorf("invalid divide number: %w", err)
		}
		return div{n}, nil

	case 'o':
		if s != "oct" {
			return nil, errors.New("unknown action")
		}
		return oct{}, nil

	case 'b':
		if s != "bksp" {
			return nil, errors.New("unknown action")
		}
		return bksp{}, nil
	}

	olds, news, ok := strings.Cut(s, "->")
	if ok {
		old, err := strconv.Atoi(olds)
		if err != nil {
			return nil, fmt.Errorf("invalid replace old number: %w", err)
		}
		new, err := strconv.Atoi(news)
		if err != nil {
			return nil, fmt.Errorf("invalid replace new number: %w", err)
		}
		return repl{old, new}, nil
	}

	n, err := strconv.Atoi(s)
	if err != nil {
		return nil, fmt.Errorf("invalid add number: %w", err)
	}
	return add{n}, nil
}

type node struct {
	num, level int
}

func main() {
	data, err := os.ReadFile(aoc.InputFile)
	if err != nil {
		aoc.Panicf("failed to read file: %s", err)
	}

	acts, err := input(data)
	if err != nil {
		aoc.Panicf("failed to get input: %s", err)
	}

	all3Act := allPossibleNActNums(acts, 3)
	allLT4 := allPossibleLessThanNums(acts, int(math.Pow10(4)))
	fmt.Println(aoc.FormatAnswers(aoc.Sum(all3Act), aoc.Sum(allLT4)))
}

func input(data []byte) ([]action, error) {
	var acts []action

	for actb := range bytes.FieldsSeq(data) {
		actstr := string(actb)
		act, err := parseAction(actstr)
		if err != nil {
			return nil, fmt.Errorf("invalid action %q: %w", actstr, err)
		}
		acts = append(acts, act)
	}

	return acts, nil
}

func allPossibleNActNums(acts []action, n int) []int {
	nums := aoc.NewSet[int]()

	curr := []node{{0, 0}}
	for len(curr) > 0 {
		var next []node
		for _, cn := range curr {
			for _, act := range acts {
				num := act.do(cn.num)
				if num != cn.num && nums.Add(num) && cn.level+1 != n {
					next = append(next, node{num, cn.level + 1})
				}
			}
		}
		curr = next
	}

	return nums.ToSlice()
}

func allPossibleLessThanNums(acts []action, n int) []int {
	nums := aoc.NewSet(0)

	oldLen := -1
	for nums.Len() > oldLen {
		oldLen = nums.Len()
		for num := range nums.Values() {
			for _, act := range acts {
				new := act.do(num)
				if new < n {
					nums.Add(new)
				}
			}
		}
	}

	return nums.ToSlice()
}
