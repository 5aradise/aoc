package aoc

import (
	"fmt"
	"math"
)

func Panicf(format string, a ...any) {
	panic(fmt.Sprintf(format, a...))
}

func FormatAnswers(ans1, ans2 any) string {
	return fmt.Sprintf("1: %v\n2: %v", ans1, ans2)
}

func Sum[N Number](sl []N) N {
	var sum N
	for _, v := range sl {
		sum += v
	}
	return sum
}

func Mul[N Number](sl []N) N {
	var mul N = 1
	for _, v := range sl {
		mul *= v
	}
	return mul
}

func Reduce[S ~[]E, E any, T any](s S, init T, proc func(acc T, v E) T) T {
	res := init
	for _, v := range s {
		res = proc(res, v)
	}
	return res
}

var Epsilon = 0.0001

func IsInteger(f float64) bool {
	return math.Abs(f-math.Round(f)) < Epsilon
}
