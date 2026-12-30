package main

import (
	"errors"
	"fmt"
	"iter"
	"math"
	"strconv"
	"strings"

	"github.com/5aradise/aoc"
)

func main() {
	lines, close, err := aoc.Lines(aoc.InputFile)
	if err != nil {
		panic(err)
	}
	locs, err := input(lines)
	if err != nil {
		aoc.Panicf("failed to get input: %s", err)
	}
	if err := close(); err != nil {
		aoc.Panicf("failed to close: %s", err)
	}

	lines2, close2, err := aoc.Lines(aoc.InputFile)
	if err != nil {
		panic(err)
	}
	defer close2()
	eqs := input2(lines2)

	shovel, _ := locs.coords("SHOVEL")
	x, _ := locate(solve(eqs), "X")
	fmt.Println(aoc.FormatAnswers(shovel, x))
}

// --- part 1 ---

func input(lines iter.Seq[string]) (locations, error) {
	locs := make(locations)
	for line := range lines {
		name, loc, err := parseLocation(line)
		if err != nil {
			return nil, fmt.Errorf("can't parse instruction %q: %w", line, err)
		}
		locs[name] = loc
	}
	return locs, nil
}

type locations map[string]location

func (locs locations) coords(loc string) (aoc.Vec2, bool) {
	l := locs[loc]
	coords, ok := l.coords(locs)
	if ok && !isAt(l) {
		locs[loc] = newAt(coords)
	}
	return coords, ok
}

func isAt(l location) bool {
	_, ok := l.(*at)
	return ok
}

type location interface {
	coords(locations) (aoc.Vec2, bool)
}

func parseLocation(s string) (string, location, error) {
	fields := strings.Fields(s)
	if len(fields) < 3 {
		return "", nil, fmt.Errorf("expected at least 3 words, but found %d", len(fields))
	}
	a := fields[0]

	if f1 := fields[1]; f1 != "is" {
		return "", nil, fmt.Errorf("expected 2nd word 'is', but found %q", f1)
	}

	switch f := fields[2]; f {
	case "at":
		if len(fields) != 4 {
			return "", nil, fmt.Errorf("expected 4 words for 'at', but found %d", len(fields))
		}
		pos, err := aoc.ParseVec2(fields[3])
		if err != nil {
			return "", nil, fmt.Errorf("failed to parse position %q: %w", fields[3], err)
		}
		return a, newAt(pos), nil

	case "between":
		if len(fields) != 6 {
			return "", nil, fmt.Errorf("expected 6 words for 'between', but found %d", len(fields))
		}
		b, c := fields[3], fields[5]
		if f4 := fields[4]; f4 != "and" {
			return "", nil, fmt.Errorf("expected 4th word 'and', but found %q", f4)
		}
		return a, newBetween(b, c), nil

	default:
		if len(fields) != 5 {
			return "", nil, fmt.Errorf("expected 5 words for 'from', but found %d", len(fields))
		}
		b := fields[4]
		if f3 := fields[3]; f3 != "from" {
			return "", nil, fmt.Errorf("expected 4th word 'from', but found %q", f3)
		}
		pos, err := aoc.ParseVec2(fields[2])
		if err != nil {
			return "", nil, fmt.Errorf("failed to parse position %q: %w", fields[2], err)
		}
		return a, newFrom(b, pos), nil
	}
}

type at struct {
	pos aoc.Vec2
}

func newAt(pos aoc.Vec2) location {
	return &at{pos}
}

func (inst *at) coords(locations) (aoc.Vec2, bool) {
	return inst.pos, true
}

type from struct {
	loc string
	dv  aoc.Vec2
}

func newFrom(loc string, dv aoc.Vec2) location {
	return &from{loc: loc, dv: dv}
}

func (inst *from) coords(locs locations) (aoc.Vec2, bool) {
	coords, ok := locs.coords(inst.loc)
	if !ok {
		return aoc.Vec2{}, false
	}
	return coords.Add(inst.dv), true
}

type between struct {
	loc1, loc2 string
}

func newBetween(loc1, loc2 string) location {
	return &between{loc1: loc1, loc2: loc2}
}

func (inst *between) coords(locs locations) (aoc.Vec2, bool) {
	coords1, ok := locs.coords(inst.loc1)
	if !ok {
		return aoc.Vec2{}, false
	}
	coords2, ok := locs.coords(inst.loc2)
	if !ok {
		return aoc.Vec2{}, false
	}
	return coords1.Add(coords2).Div(2), true
}

// --- part 2 ---

type vec2 struct {
	x, y float64
}

func vec2FromAoc(v aoc.Vec2) vec2 {
	return vec2{x: float64(v.X), y: float64(v.Y)}
}

func (v vec2) toAoc() aoc.Vec2 {
	return aoc.Vec2{X: int(math.Round(v.x)), Y: int(math.Round(v.y))}
}

func (v vec2) add(dv vec2) vec2 {
	return vec2{x: v.x + dv.x, y: v.y + dv.y}
}

func (v vec2) mul(a float64) vec2 {
	return vec2{x: v.x * a, y: v.y * a}
}

func (v vec2) div(a float64) vec2 {
	return vec2{x: v.x / a, y: v.y / a}
}

// exp = term
type equation struct {
	expr map[string]float64
	term vec2
}

func newEquation(term vec2) *equation {
	return &equation{expr: map[string]float64{}, term: term}
}

func (eq *equation) String() string {
	var b strings.Builder

	first := true
	for V, k := range eq.expr {
		if sk := strconv.FormatFloat(k, 'f', -1, 64); sk[0] != '-' {
			if first {
				first = false
			} else {
				b.WriteString("+ ")
			}
			b.WriteString(sk)
		} else {
			if first {
				first = false
				b.WriteString("-")
			} else {
				b.WriteString("- ")
			}
			b.WriteString(sk[1:])
		}
		b.WriteString(V)

		b.WriteByte(' ')
	}

	b.WriteByte('=')

	b.WriteString(" (")
	b.WriteString(strconv.FormatFloat(eq.term.x, 'f', -1, 64))
	b.WriteRune(',')
	b.WriteString(strconv.FormatFloat(eq.term.y, 'f', -1, 64))
	b.WriteRune(')')
	return b.String()
}

func parseEquation(s string) (*equation, error) {
	fields := strings.Fields(s)
	if len(fields) < 3 {
		return nil, fmt.Errorf("expected at least 3 words, but found %d", len(fields))
	}
	if f1 := fields[1]; f1 != "is" {
		return nil, fmt.Errorf("expected 2nd word 'is', but found %q", f1)
	}

	// A is ...
	A := fields[0]

	switch f := fields[2]; f {
	case "at":
		if len(fields) != 4 {
			return nil, fmt.Errorf("expected 4 words for 'at', but found %d", len(fields))
		}
		term, err := aoc.ParseVec2(fields[3])
		if err != nil {
			return nil, fmt.Errorf("failed to parse position %q: %w", fields[3], err)
		}

		// ... at [term]
		// 1A = [term]
		eq := newEquation(vec2FromAoc(term))
		eq.add(1, A)
		return eq, nil

	case "between":
		if len(fields) != 6 {
			return nil, fmt.Errorf("expected 6 words for 'between', but found %d", len(fields))
		}
		if f4 := fields[4]; f4 != "and" {
			return nil, fmt.Errorf("expected 4th word 'and', but found %q", f4)
		}

		// ... between B and C
		// (B + C)/2 = A
		// B + C = 2A
		// 2A - 1B - 1C = 0
		B, C := fields[3], fields[5]
		eq := newEquation(vec2{})
		eq.add(2, A)
		eq.add(-1, B)
		eq.add(-1, C)
		return eq, nil

	default:
		if len(fields) != 5 {
			return nil, fmt.Errorf("expected 5 words for 'from', but found %d", len(fields))
		}
		if f3 := fields[3]; f3 != "from" {
			return nil, fmt.Errorf("expected 4th word 'from', but found %q", f3)
		}

		// ... [term] from B
		// B + [term] = A
		// 1A - 1B = [term]
		B := fields[4]
		term, err := aoc.ParseVec2(fields[2])
		if err != nil {
			return nil, fmt.Errorf("failed to parse position %q: %w", fields[2], err)
		}
		eq := newEquation(vec2FromAoc(term))
		eq.add(1, A)
		eq.add(-1, B)
		return eq, nil
	}
}

func (eq *equation) add(k float64, V string) {
	k += eq.expr[V]
	if k != 0 {
		eq.expr[V] = k
	} else {
		delete(eq.expr, V)
	}
}

// Math explanation:
//
//	eq1:  {cV + k1R = b
//	eq2:  { V + k2S = d | *(-c)
//
//	{cV + k1R = b		|
//	{					| +
//	{-cV - ck2S = -cd	|
//
//	(cV - cV) + k1R - ck2S = b - cd
func (eq1 *equation) replace(V string, eq2 *equation) {
	c, ok := eq1.expr[V]
	if !ok {
		return
	}

	for S, k2 := range eq2.expr {
		eq1.add(-c*k2, S)
	}
	d := eq2.term
	eq1.term = eq1.term.add(d.mul(-c))
}

// eq:	c[pivot] + kR = b | /c
//
//	c[pivot]/c + kR/c = b/c
//	1[pivot] + (k/c)R = b/c
func (eq *equation) norm(pivot string) {
	c := eq.expr[pivot]
	for R, k := range eq.expr {
		eq.expr[R] = k / c
	}
	eq.term = eq.term.div(c)
}

func input2(lines iter.Seq[string]) iter.Seq[*equation] {
	return func(yield func(*equation) bool) {
		for line := range lines {
			eq, err := parseEquation(line)
			if err != nil {
				aoc.Panicf("invalid equation: %s", err)
			}
			if !yield(eq) {
				return
			}
		}
	}
}

func solve(eqs iter.Seq[*equation]) map[string]*equation {
	pivots := make(map[string]*equation)
	for eq := range eqs {
		// replacing parts of expression with known variables
		var known []string
		for V := range eq.expr {
			if _, ok := pivots[V]; ok {
				known = append(known, V)
			}
		}
		for _, V := range known {
			eq.replace(V, pivots[V])
		}

		// eq: 0 = 0 - no new information
		if len(eq.expr) == 0 {
			continue
		}

		// choose a main variable and normalizing for it
		var pivot string
		for V := range eq.expr {
			pivot = V
			break
		}
		eq.norm(pivot)

		// replacing parts of known expressions with new variable
		for _, pivotsEq := range pivots {
			pivotsEq.replace(pivot, eq)
		}

		pivots[pivot] = eq
	}
	return pivots
}

func locate(pivots map[string]*equation, V string) (aoc.Vec2, error) {
	// fmt.Println(pivots)

	eq, ok := pivots[V]
	if !ok {
		return aoc.Vec2{}, errors.New("variable is not difined")
	}
	if len(eq.expr) != 1 {
		return aoc.Vec2{},
			fmt.Errorf("variable has no precise definition and appears in the equation (%v=%v)",
				eq.expr, eq.term)
	}

	return eq.term.toAoc(), nil
}
