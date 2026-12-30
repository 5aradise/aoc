package aoc

import (
	"bufio"
	"errors"
	"fmt"
	"iter"
	"math"
	"os"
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

func Lines(file string) (lines iter.Seq[string], close func() error, err error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open file: %w", err)
	}

	sc := bufio.NewScanner(f)
	return func(yield func(string) bool) {
			for sc.Scan() {
				if !yield(sc.Text()) {
					return
				}
			}
		}, func() error {
			var errs []error
			if cerr := f.Close(); cerr != nil {
				errs = append(errs, fmt.Errorf("failed to close file: %w", cerr))
			}
			if scerr := sc.Err(); scerr != nil {
				errs = append(errs, fmt.Errorf("failed to scan file: %w", scerr))
			}
			return errors.Join(errs...)
		}, nil
}
