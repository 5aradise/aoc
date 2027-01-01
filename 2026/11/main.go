package main

import (
	"fmt"
	"iter"
	"slices"
	"strconv"
	"strings"

	"github.com/5aradise/aoc"
)

type rng [2]int

func (r rng) len() int {
	return r[1] - r[0] + 1
}

func concat(rs ...rng) []rng {
	slices.SortFunc(rs, func(a, b rng) int {
		return a[0] - b[0]
	})

	var out []rng
	for _, r := range rs {
		if n := len(out); n > 0 && r[0] <= out[n-1][1]+1 {
			out[n-1][1] = max(out[n-1][1], r[1])
		} else {
			out = append(out, r)
		}
	}
	return out
}

type instruction interface {
	run(int) int
	reverse(res rng) []rng
}

type add struct {
	d int
}

func (inst add) run(v int) int {
	return v + inst.d
}

func (inst add) reverse(res rng) []rng {
	return []rng{{res[0] - inst.d, res[1] - inst.d}}
}

type sub struct {
	d int
}

func (inst sub) run(v int) int {
	return inst.d - v
}

func (inst sub) reverse(res rng) []rng {
	return []rng{{inst.d - res[1], inst.d - res[0]}}
}

type condLess struct {
	cond int
	inst instruction
}

func (inst condLess) run(v int) int {
	if v < inst.cond {
		v = inst.inst.run(v)
	}
	return v
}

func (inst condLess) reverse(res rng) []rng {
	var out []rng
	if v := inst.inst.reverse(res)[0]; v[0] < inst.cond {
		out = append(out, rng{v[0], min(v[1], inst.cond-1)})
	}
	if res[1] >= inst.cond {
		out = append(out, rng{max(res[0], inst.cond), res[1]})
	}
	return out
}

type condGreat struct {
	cond int
	inst instruction
}

func (inst condGreat) run(v int) int {
	if v > inst.cond {
		v = inst.inst.run(v)
	}
	return v
}

func (inst condGreat) reverse(res rng) []rng {
	var out []rng
	if v := inst.inst.reverse(res)[0]; v[1] > inst.cond {
		out = append(out, rng{max(v[0], inst.cond+1), v[1]})
	}
	if res[0] <= inst.cond {
		out = append(out, rng{res[0], min(res[1], inst.cond)})
	}
	return out
}

func main() {
	lines, close, err := aoc.Lines(aoc.InputFile)
	if err != nil {
		panic(err)
	}
	defer close()

	insts, err := input(lines)
	if err != nil {
		panic(err)
	}

	// part 1
	acc := 2026
	for _, inst := range insts {
		acc = inst.run(acc)
	}

	// part 2
	res := []rng{{2026, 2026}}
	for _, inst := range slices.Backward(insts) {
		var curr []rng
		for _, r := range res {
			curr = append(curr, inst.reverse(r)...)
		}
		res = concat(curr...)
	}
	var resLen int
	for _, r := range res {
		resLen += r.len()
	}

	fmt.Println(aoc.FormatAnswers(acc, resLen))
}

func input(lines iter.Seq[string]) ([]instruction, error) {
	var res []instruction
	for line := range lines {
		inst, err := parseInstruction(line)
		if err != nil {
			return nil, err
		}
		res = append(res, inst)
	}
	return res, nil
}

func parseInstruction(line string) (instruction, error) {
	words := strings.Fields(line)
	var base instruction
	first, second := words[2], words[4]
	switch {
	case first == "acc":
		d, err := strconv.Atoi(second)
		if err != nil {
			return nil, err
		}
		base = add{d}
	case second == "acc":
		d, err := strconv.Atoi(first)
		if err != nil {
			return nil, err
		}
		base = sub{d}
	}

	words = words[5:]
	if len(words) == 0 {
		return base, nil
	}

	d, err := strconv.Atoi(words[3])
	if err != nil {
		return nil, err
	}
	switch words[2] {
	case "<":
		return condLess{cond: d, inst: base}, nil
	case ">":
		return condGreat{cond: d, inst: base}, nil
	}
	return nil, fmt.Errorf("bad instruction: %q", line)
}
