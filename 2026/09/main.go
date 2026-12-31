package main

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/5aradise/aoc"
)

type grid [][]byte

func (g grid) apply(traces map[aoc.Vec2]byte) {
	for pos, trace := range traces {
		g[pos.Y][pos.X] = trace
	}
}

func (g grid) String() string {
	var b strings.Builder
	for _, line := range g {
		b.Write(line)
		b.WriteByte('\n')
	}
	return b.String()
}

func (g grid) at(pos aoc.Vec2, add map[aoc.Vec2]byte) byte {
	if add != nil {
		if v, ok := add[pos]; ok {
			return v
		}
	}
	return g[pos.Y][pos.X]
}

func (g grid) timeToPrint() time.Duration {
	var res time.Duration
	for y, row := range g {
		for x, tile := range row {
			res += tileTTP(tile) * time.Duration(1+y+1000*x)
		}
	}
	return res
}

func tileTTP(tile byte) time.Duration {
	var k int
	switch tile {
	case '|':
		k = 2
	case '-':
		k = 3
	case 'F':
		k = 5
	case '7':
		k = 7
	case 'L':
		k = 11
	case 'J':
		k = 13
	default:
		k = 0
	}
	return time.Duration(k) * time.Microsecond
}

func main() {
	data, err := os.ReadFile(aoc.InputFile)
	if err != nil {
		panic(err)
	}

	g := input(data)
	deduceTraces(g, nil, true)
	ttp := g.timeToPrint().Microseconds()
	fullyDeduceTraces(g)
	fttp := g.timeToPrint().Microseconds()
	fmt.Println(aoc.FormatAnswers(ttp, fttp))
}

func input(data []byte) grid {
	return slices.Collect(func(yield func([]byte) bool) {
		for line := range bytes.Lines(data) {
			yield(bytes.TrimRight(line, "\r\n"))
		}
	})
}

func deduceTraces(g grid, add map[aoc.Vec2]byte, write bool) bool {
	for deduced := true; deduced; {
		deduced = false
		for y, row := range g {
			for x, tile := range row {
				if tile == '.' {
					traces := deduceTrace(g, aoc.Vec2{X: x, Y: y}, add)
					switch len(traces) {
					case 0:
						return false
					case 1:
						if write {
							g[y][x] = traces[0]
						} else {
							add[aoc.Vec2{X: x, Y: y}] = traces[0]
						}
						deduced = true
					}
				}
			}
		}
	}
	return true
}

func deduceTrace(g grid, pos aoc.Vec2, add map[aoc.Vec2]byte) []byte {
	var (
		tt, _ = tile(g, pos.Add(aoc.Vec2{X: 0, Y: -1}), add)
		bt, _ = tile(g, pos.Add(aoc.Vec2{X: 0, Y: +1}), add)
		lt, _ = tile(g, pos.Add(aoc.Vec2{X: -1, Y: 0}), add)
		rt, _ = tile(g, pos.Add(aoc.Vec2{X: +1, Y: 0}), add)
	)

	var (
		t = slices.Contains([]byte{'|', 'F', '7'}, tt)
		b = slices.Contains([]byte{'|', 'J', 'L'}, bt)
		l = slices.Contains([]byte{'-', 'F', 'L'}, lt)
		r = slices.Contains([]byte{'-', 'J', '7'}, rt)

		td = tt == '.'
		bd = bt == '.'
		ld = lt == '.'
		rd = rt == '.'
	)

	var conns int
	if t {
		conns++
	}
	if b {
		conns++
	}
	if l {
		conns++
	}
	if r {
		conns++
	}
	switch conns {
	case 0:
		var res []byte
		if ld && rd {
			res = append(res, '-')
		}
		if td && bd {
			res = append(res, '|')
		}
		if bd && rd {
			res = append(res, 'F')
		}
		if bd && ld {
			res = append(res, '7')
		}
		if td && rd {
			res = append(res, 'L')
		}
		if td && ld {
			res = append(res, 'J')
		}
		return res

	case 1:
		switch {
		case t:
			var res []byte
			if bd {
				res = append(res, '|')
			}
			if ld {
				res = append(res, 'J')
			}
			if rd {
				res = append(res, 'L')
			}
			return res
		case b:
			var res []byte
			if td {
				res = append(res, '|')
			}
			if ld {
				res = append(res, '7')
			}
			if rd {
				res = append(res, 'F')
			}
			return res
		case l:
			var res []byte
			if rd {
				res = append(res, '-')
			}
			if td {
				res = append(res, 'J')
			}
			if bd {
				res = append(res, '7')
			}
			return res
		case r:
			var res []byte
			if ld {
				res = append(res, '-')
			}
			if td {
				res = append(res, 'L')
			}
			if bd {
				res = append(res, 'F')
			}
			return res
		default:
			panic("1 is not 1")
		}

	case 2:
		switch {
		case l && r:
			return []byte{'-'}
		case b && r:
			return []byte{'F'}
		case b && l:
			return []byte{'7'}
		case t && r:
			return []byte{'L'}
		case t && l:
			return []byte{'J'}
		case t && b:
			return []byte{'|'}
		default:
			panic("2 is not 2")
		}

	default:
		return nil
	}
}

func tile(g grid, pos aoc.Vec2, add map[aoc.Vec2]byte) (byte, bool) {
	if (pos.Y < 0 || len(g) <= pos.Y) || (pos.X < 0 || len(g[pos.Y]) <= pos.X) {
		return 0, false
	}
	return g.at(pos, add), true
}

// Solved with Claude.
//
// Me:
//   - the backtracking search: walk along the loop, try every trace that fits
//     the next unknown tile, accept the loop only if it visits every tile
//   - the idea to map the ends of already known paths to each other, so that
//     they are not walked again on every try
//
// Claude:
//   - the implementation of that map (knownPaths) and the jumps over known
//     paths in move
//   - the idea and implementation of dropping the traces that close a loop too
//     early (deduceByLoops, closesLoop), which solves my input without the search
//   - the fix in input, which was cutting off the last tile of the file
func fullyDeduceTraces(g grid) {
	for deduceByLoops(g) {
		deduceTraces(g, nil, true)
	}

	unknown = countUnknown(g)
	if unknown == 0 {
		return
	}

	paths := knownPaths(g)
	var before aoc.Vec2
loop:
	for y, row := range g {
		for x := range row {
			pos := aoc.Vec2{X: x, Y: y}
			if _, ok := paths[pos]; !ok {
				continue
			}
			for _, n := range connections(g[y][x], pos) {
				if t, ok := tile(g, n, nil); ok && t == '.' {
					start, before = pos, n
					break loop
				}
			}
		}
	}

	fullyDeduced := make(map[aoc.Vec2]byte)
	move(g, paths, fullyDeduced, before, start)
	g.apply(fullyDeduced)
}

var (
	start   aoc.Vec2
	unknown int
)

func countUnknown(g grid) int {
	var res int
	for _, row := range g {
		res += bytes.Count(row, []byte{'.'})
	}
	return res
}

func deduceByLoops(g grid) bool {
	var (
		deduced = false
		left    = countUnknown(g)
		paths   = knownPaths(g)
	)
	for y, row := range g {
		for x, t := range row {
			if t != '.' || left <= 2 {
				continue
			}

			pos := aoc.Vec2{X: x, Y: y}
			traces := slices.DeleteFunc(deduceTrace(g, pos, nil), func(trace byte) bool {
				return closesLoop(g, paths, trace, pos)
			})
			if len(traces) == 1 {
				g[y][x] = traces[0]
				left--
				paths = knownPaths(g)
				deduced = true
			}
		}
	}
	return deduced
}

func closesLoop(g grid, paths map[aoc.Vec2]aoc.Vec2, trace byte, pos aoc.Vec2) bool {
	conns := connections(trace, pos)
	for i, begin := range conns {
		next := conns[1-i]
		end, ok := paths[begin]
		if !ok || g.at(next, nil) != '.' {
			continue
		}
		endConns := connections(g.at(end, nil), end)
		if slices.Contains(endConns[:], next) {
			return true
		}
	}
	return false
}

func knownPaths(g grid) map[aoc.Vec2]aoc.Vec2 {
	paths := make(map[aoc.Vec2]aoc.Vec2)
	for y, row := range g {
		for x, t := range row {
			if t == '.' || t == '#' {
				continue
			}

			begin := aoc.Vec2{X: x, Y: y}
			if _, ok := paths[begin]; ok {
				continue
			}
			for _, from := range connections(t, begin) {
				if ct, ok := tile(g, from, nil); !ok || ct != '.' {
					continue
				}

				end := begin
				for {
					next := step(g.at(end, nil), from, end)
					if nt, ok := tile(g, next, nil); !ok || nt == '.' {
						break
					}
					from, end = end, next
				}
				paths[begin] = end
				paths[end] = begin
				break
			}
		}
	}
	return paths
}

func connections(tile byte, pos aoc.Vec2) [2]aoc.Vec2 {
	var (
		t = pos.Add(aoc.Vec2{X: 0, Y: -1})
		b = pos.Add(aoc.Vec2{X: 0, Y: +1})
		l = pos.Add(aoc.Vec2{X: -1, Y: 0})
		r = pos.Add(aoc.Vec2{X: +1, Y: 0})
	)
	switch tile {
	case '|':
		return [2]aoc.Vec2{t, b}
	case '-':
		return [2]aoc.Vec2{l, r}
	case 'F':
		return [2]aoc.Vec2{b, r}
	case '7':
		return [2]aoc.Vec2{b, l}
	case 'L':
		return [2]aoc.Vec2{t, r}
	case 'J':
		return [2]aoc.Vec2{t, l}
	default:
		panic("tile is not deduced")
	}
}

func step(tile byte, from aoc.Vec2, curr aoc.Vec2) aoc.Vec2 {
	conns := connections(tile, curr)
	if conns[0].Equal(from) {
		return conns[1]
	}
	return conns[0]
}

func move(g grid, paths map[aoc.Vec2]aoc.Vec2, decisions map[aoc.Vec2]byte, from aoc.Vec2, curr aoc.Vec2) bool {
	if end, ok := paths[curr]; ok && !end.Equal(curr) {
		conns := connections(g.at(end, nil), end)
		if g.at(conns[0], nil) == '.' {
			from = conns[1]
		} else {
			from = conns[0]
		}
		curr = end
	}

	next := step(g.at(curr, decisions), from, curr)
	if next.Equal(start) {
		return len(decisions) == unknown
	}

	if g.at(next, decisions) == '.' {
		traces := deduceTrace(g, next, decisions)
		for _, trace := range traces {
			try := maps.Clone(decisions)
			try[next] = trace
			if move(g, paths, try, curr, next) {
				maps.Copy(decisions, try)
				return true
			}
		}
		return false
	}
	return move(g, paths, decisions, curr, next)
}
