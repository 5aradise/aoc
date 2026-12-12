package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/5aradise/aoc"
)

type code = []byte

const anyChar byte = '?'

func main() {
	f, err := os.Open(aoc.InputFile)
	if err != nil {
		aoc.Panicf("failed to open file: %s", err)
	}
	defer f.Close()

	codes, fullCode, err := input(f)
	if err != nil {
		aoc.Panicf("failed to get input: %s", err)
	}

	var totalInsts int
	for _, code := range codes {
		totalInsts += len(insts(code))
	}
	fmt.Println(aoc.FormatAnswers(totalInsts, len(insts(fullCode))))
}

func input(r io.Reader) ([]code, code, error) {
	var codes []code

	sc := bufio.NewScanner(r)
	for sc.Scan() {
		codes = append(codes, bytes.Clone(sc.Bytes()))
	}
	if err := sc.Err(); err != nil {
		return nil, nil, fmt.Errorf("scanner: %w", err)
	}

	return codes, slices.Concat(codes...), nil
}

func insts(c code) code {
	insts := bytes.Clone(c[:1])
	for {
		i, inst := instToAdd(c, insts)
		if i < 0 {
			break
		}

		insts = insertInst(c, insts, i, inst)
	}
	return insts
}

func insertInst(code code, insts code, i int, ch byte) code {
	if insts[i] == anyChar {
		insts[i] = ch
		return insts
	}

	insts = bytes.Clone(code[:len(insts)+1])
	i, ch = instToAdd(code, insts)
	if i >= 0 {
		return insertInst(code, insts, i, ch)
	}

	return insts
}

func instToAdd(code, insts code) (int, byte) {
	for part := range slices.Chunk(code, len(insts)) {
		if i := diff(part, insts); i >= 0 {
			return i, part[i]
		}
	}
	return -1, 0
}

func diff(code, insts code) int {
	for i, cch := range code {
		inst := insts[i]

		if cch != anyChar && cch != inst {
			return i
		}
	}
	return -1
}
