package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/5aradise/aoc"
)

func main() {
	data, err := os.ReadFile(aoc.ExampleFile)
	if err != nil {
		panic(err)
	}

	regions := input(data)
	fmt.Println(aoc.FormatAnswers(
		calc(regions, instructionsSingle), calc(regions, instructionsBroadcast)))
}

type grid [][]byte

func (g grid) String() string {
	var b strings.Builder
	for _, row := range g {
		b.Write(row)
		b.WriteByte('\n')
	}
	return b.String()
}

func input(data []byte) [][]grid {
	var res [][]grid
	for region := range bytes.SplitSeq(data, []byte("\n\n")) {
		res = append(res, parseRegion(region))
	}
	return res
}

func parseRegion(data []byte) []grid {
	rows := bytes.Split(data, []byte("\n"))
	var robots []int
	for i, cell := range rows[1] {
		if cell == '@' {
			robots = append(robots, i)
		}
	}
	region := make([]grid, len(robots))
	next := func(curr int, row []byte) int {
		if curr+1 >= len(robots) {
			return len(row)
		}
		return robots[curr+1]
	}
	for n, robot := range robots {
		for _, row := range rows {
			region[n] = append(region[n], row[robot-1:next(n, row)])
		}
	}
	return region
}

func calc(regions [][]grid, instructions func([]grid) int) int {
	res := 1
	for _, reg := range regions {
		res *= instructions(reg)
	}
	return res
}

func instructionsSingle(region []grid) int {
	var res int
	robot := aoc.Vec2{X: 1, Y: 1}
	for _, g := range region {
		for _, next := range []byte{'B', 'R'} {
			if path := move(g, robot, next); path != nil {
				res += len(path)
			}
		}
	}
	return res
}

func move(g grid, pos aoc.Vec2, dir byte) []byte {
	var dv aoc.Vec2
	switch dir {
	case 'T':
		dv = aoc.Vec2{X: 0, Y: -1}
	case 'B':
		dv = aoc.Vec2{X: 0, Y: +1}
	case 'L':
		dv = aoc.Vec2{X: -1, Y: 0}
	case 'R':
		dv = aoc.Vec2{X: +1, Y: 0}
	default:
		aoc.Panicf("unknown dir: %s", string(dir))
	}

	pos = pos.Add(dv)
	switch g[pos.Y][pos.X] {
	case '.':
		op := opposite(dir)
		for _, next := range []byte{'T', 'B', 'L', 'R'} {
			if next == op {
				continue
			}
			if path := move(g, pos, next); path != nil {
				return append(path, dir)
			}
		}
		return nil
	case '#':
		return nil
	case 'S':
		return []byte{dir}
	default:
		panic("unexpected cell")
	}
}

func opposite(dir byte) byte {
	switch dir {
	case 'T':
		return 'B'
	case 'B':
		return 'T'
	case 'L':
		return 'R'
	case 'R':
		return 'L'
	default:
		aoc.Panicf("unknown dir: %s", string(dir))
		return 0
	}
}

func instructionsBroadcast(region []grid) int {
	return 0 // TODO
}
