package main

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/5aradise/aoc"
)

func main() {
	data, err := os.ReadFile(aoc.InputFile)
	if err != nil {
		panic(err)
	}
	ps1, err := input(data)
	if err != nil {
		panic(err)
	}

	ps2 := ps1
	ps2.start += 100000000000000

	fmt.Println(aoc.FormatAnswers(password1(ps1), password2(ps2)))
}

type params struct {
	seed   string
	start  int
	length int
}

func input(data []byte) (params, error) {
	lines := bytes.Split(data, []byte("\n"))
	if len(lines) < 3 {
		return params{}, errors.New("not enough lines")
	}

	seed, ok := bytes.CutPrefix(lines[0], []byte("Seed: "))
	if !ok {
		return params{}, errors.New("invalid seed line")
	}
	startb, ok := bytes.CutPrefix(lines[1], []byte("Password start: "))
	if !ok {
		return params{}, errors.New("invalid start line")
	}
	start, err := strconv.Atoi(string(startb))
	if err != nil {
		return params{}, fmt.Errorf("invalid start string: %w", err)
	}
	lengthb, ok := bytes.CutPrefix(lines[2], []byte("Password length: "))
	if !ok {
		return params{}, errors.New("invalid length line")
	}
	length, err := strconv.Atoi(string(lengthb))
	if err != nil {
		return params{}, fmt.Errorf("invalid length string: %w", err)
	}
	return params{
		seed:   string(seed),
		start:  start,
		length: length,
	}, nil
}

func password1(ps params) string {
	fullLen := ps.start - 1 + ps.length

	s := append(make([]byte, 0, fullLen), ps.seed...)
	for i := 1; len(s) < fullLen; i++ {
		ext := bytes.Clone(s[i-1 : i-1+i])
		slices.Reverse(ext)

		if len(s)+len(ext) > fullLen {
			ext = ext[:fullLen-len(s)]
		}
		s = append(s, ext...)
	}
	return string(s[ps.start-1 : fullLen])
}

func password2(ps params) string {
	var s strings.Builder
	s.Grow(ps.length)
	for i := 0; i < ps.length; i++ {
		s.WriteByte(ps.seed[indexInBase(len(ps.seed), ps.start-1+i)])
	}
	return s.String()
}

func indexInBase(base, i int) int {
	for i >= base {
		i = stepBack(base, i)
	}
	return i
}

//	[...base...][1][22][333][4444][...n...]
//							  n(n-1)/2  n(n+1)/2
//	i in [...n...] => [base] + n(n-1)/2 <= [i] <= [base] + n(n+1)/2
//
// Math explanation:
//
//	[base] + n(n-1)/2 <= [i] | *2
//	2[base] + n(n-1) - 2[i] <= 0
//	n^2 - n + 2([base]-[i]) <= 0
//
//	D = 1 - 4*2([base]-[i]) = 1 + 8([i]-[base])
//
//	{n <= (1+sqrt{1+8([i]-[base])})/2
//	{n is int
//
//	n < int((1+sqrt{1+8([i]-[base])})/2)
func stepBack(base, i int) int {
	n := int((1 + math.Sqrt(1+8*float64(i-base))) / 2)
	in := i - (base + n*(n-1)/2)
	lastBackNIdx := ((n - 1) + n) - 1 // [1]{2[2}33] => [...n-1...][...n...]
	return lastBackNIdx - in          // '-' because of reversing
}
