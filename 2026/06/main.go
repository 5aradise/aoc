package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/5aradise/aoc"
)

type grid struct {
	conns  map[int]aoc.Set[int]
	currCs int
	cs     [8][4]int
	s      int
}

func newGrid() grid {
	return grid{conns: make(map[int]aoc.Set[int]), currCs: -1}
}

func (g grid) addConn(a, b int) {
	if conns, ok := g.conns[a]; ok {
		conns.Add(b)
	} else {
		g.conns[a] = aoc.NewSet(b)
	}
	if conns, ok := g.conns[b]; ok {
		conns.Add(a)
	} else {
		g.conns[b] = aoc.NewSet(a)
	}
}

func (g grid) deleteID(id int) {
	for cid := range g.conns[id].Values() {
		if conns, ok := g.conns[cid]; ok {
			conns.Delete(id)
		}
	}
	delete(g.conns, id)
}

func (g *grid) side() int {
	if g.s == 0 {
		g.s = int(math.Sqrt(float64(len(g.conns))))
	}
	return g.s
}

func (g grid) clone() grid {
	g.conns = cloneConns(g.conns)
	return g
}

func cloneConns(bconns map[int]aoc.Set[int]) map[int]aoc.Set[int] {
	conns := make(map[int]aoc.Set[int], len(bconns))
	for id, cs := range bconns {
		conns[id] = cs.Clone()
	}
	return conns
}

func main() {
	f, err := os.Open(aoc.InputFile)
	if err != nil {
		aoc.Panicf("failed to open file: %s", err)
	}
	defer f.Close()

	conns, err := input(f)
	if err != nil {
		aoc.Panicf("failed to get input: %s", err)
	}

	mconns, ccons, mycconns := conns, conns.clone(), conns.clone()

	_ = myCoords(mycconns,
		point{id: 1, pos: aoc.Vec2{X: 47, Y: 30}},
		point{id: 2, pos: aoc.Vec2{X: 29, Y: 59}},
		point{id: 3, pos: aoc.Vec2{X: 56, Y: 35}},
		2026,
	)
	fmt.Println(aoc.FormatAnswers(midID(mconns), coords(ccons,
		point{id: 1, pos: aoc.Vec2{X: 47, Y: 30}},
		point{id: 2, pos: aoc.Vec2{X: 29, Y: 59}},
		point{id: 3, pos: aoc.Vec2{X: 56, Y: 35}},
		2026,
	)))
}

func input(r io.Reader) (grid, error) {
	g := newGrid()

	sc := bufio.NewScanner(r)
	for sc.Scan() {
		idstr, connected, ok := strings.Cut(sc.Text(), "-")
		if !ok {
			return grid{}, fmt.Errorf("%q invalid line format: no '-'", sc.Text())
		}

		id, err := strconv.Atoi(idstr)
		if err != nil {
			return grid{}, fmt.Errorf("%q invalid line format: first id is not a number: %w", sc.Text(), err)
		}
		for connstr := range strings.SplitSeq(connected, ",") {
			connID, err := strconv.Atoi(connstr)
			if err != nil {
				return grid{}, fmt.Errorf("%q invalid line format: connected id is not a number: %w", sc.Text(), err)
			}
			g.addConn(id, connID)
		}
	}
	if err := sc.Err(); err != nil {
		return grid{}, fmt.Errorf("scanner: %w", err)
	}

	return g, nil
}

func midID(g grid) int {
	for len(g.conns) != 1 {
		var toDelete []int
		for id, cids := range g.conns {
			if cids.Len() < 4 {
				toDelete = append(toDelete, id)
			}
		}
		for _, id := range toDelete {
			g.deleteID(id)
		}
	}

	var mid int
	for id := range g.conns {
		mid = id
	}
	return mid
}

type point struct {
	id  int
	pos aoc.Vec2
}

func myCoords(g grid, a, b, c point, id int) []aoc.Vec2 {
	minB, maxB, sum := myXYBoundSum(g, []point{a, b, c}, id)

	// Math explanation:
	//
	//	{ minB.Y <= y <= maxB.Y
	//	{ x + y = sum
	//
	//	{ minB.Y <= sum - x <= maxB.Y  |  *(-1)
	//	{ y = sum - x
	//
	//	-maxB.Y <= x - sum <= -minB.Y  | +sum
	//  sum - maxB.Y <= x <= sum - minB.Y
	var (
		minX2 = sum - maxB.Y
		maxX2 = sum - minB.Y
	)

	// Math explanation:
	//
	//	{ minB.X <= x <= maxB.X
	//	{ minX2  <= x <= maxX2
	//  take the narrowest boundaries
	var (
		minX = max(minB.X, minX2)
		maxX = min(maxB.X, maxX2)
	)

	// brute force :)
	res := make([]aoc.Vec2, 0, maxX-minX+1)
	for x := minX; x <= maxX; x++ {
		res = append(res, aoc.Vec2{X: x, Y: sum - x})
	}
	return res
}

// Math explanation:
//
//	inB.X <= target.X <= maxB.X
//	minB.Y <= target.Y <= maxB.Y
//	target.X + target.Y = sum
func myXYBoundSum(g grid, points []point, target int) (minB, maxB aoc.Vec2, sum int) {
	ids := make([]int, len(points))
	for i, p := range points {
		ids[i] = p.id
	}
	pointsD := g.dist(target, ids)

	minB = aoc.Vec2{X: math.MinInt, Y: math.MinInt}
	maxB = aoc.Vec2{X: math.MaxInt, Y: math.MaxInt}

	for i, p := range points {
		d := pointsD[i]
		minB = aoc.Vec2{X: max(minB.X, p.pos.X-d), Y: max(minB.Y, p.pos.Y-d)}
		maxB = aoc.Vec2{X: min(maxB.X, p.pos.X+d), Y: min(maxB.Y, p.pos.Y+d)}
	}
	sum = points[0].pos.X + points[0].pos.Y + pointsD[0]
	return
}

func (g *grid) dist(from int, to []int) []int {
	conns := cloneConns(g.conns)

	toIdxs := make(map[int]int, len(to))
	for i, toID := range to {
		toIdxs[toID] = i
	}
	res := make([]int, len(to))

	curr, next := []int{from}, []int(nil)
	for d := 1; len(toIdxs) > 0; d++ {
		for _, p := range curr {
			for c := range conns[p].Values() {
				next = append(next, c)
				if i, ok := toIdxs[c]; ok {
					res[i] = d
					delete(toIdxs, c)
				}
			}
			delete(conns, p)
		}
		curr, next = next, nil
	}

	return res
}

// A HUGE thank you for the explanation: https://www.reddit.com/r/adventofcode/s/GXN9oM2bpi
func coords(g grid, a, b, c point, target int) aoc.Vec2 {
	for g.rotate() {
		if g.pos(b.id, a).Equal(b.pos) && g.pos(c.id, a).Equal(c.pos) {
			return g.pos(target, a)
		}
	}
	return aoc.Vec2{}
}

func (g *grid) distFromEdges(p int) aoc.Vec2 {
	cs := g.corners()
	ds := g.dist(p, cs[:3])
	return aoc.Vec2{
		X: (ds[0] + ds[1] - g.side()) / 2,
		Y: (ds[0] + ds[2] - g.side()) / 2,
	}
}

func (g *grid) pos(p int, rel point) aoc.Vec2 {
	pd := g.distFromEdges(p)
	reld := g.distFromEdges(rel.id)
	return aoc.Vec2{
		X: rel.pos.X + (pd.X - reld.X),
		Y: rel.pos.Y + (pd.Y - reld.Y),
	}
}

// c0 --- c2
// |      |
// |      |
// c1 --- c3
func (g *grid) corners() [4]int {
	if g.cs != [8][4]int{} {
		return g.cs[g.currCs]
	}

	var res []int
	for id, conns := range g.conns {
		if conns.Len() == 2 {
			res = append(res, id)
		}
	}
	ds := g.dist(res[0], res[1:])
	d := func(id int) int {
		return ds[slices.Index(res[1:], id)]
	}
	slices.SortFunc(res[1:], func(id1, id2 int) int {
		return d(id1) - d(id2)
	})
	g.cs = [8][4]int{
		{res[0], res[1], res[2], res[3]},
		{res[0], res[2], res[1], res[3]},
		{res[1], res[0], res[3], res[2]},
		{res[1], res[3], res[0], res[2]},
		{res[2], res[0], res[3], res[1]},
		{res[2], res[3], res[0], res[1]},
		{res[3], res[1], res[2], res[0]},
		{res[3], res[2], res[1], res[0]},
	}

	return g.cs[g.currCs]
}

func (g *grid) rotate() bool {
	if g.currCs == 7 {
		return false
	}

	g.currCs++
	return true
}
