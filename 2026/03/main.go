package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/5aradise/aoc"
)

const tree = byte('#')

type grid struct {
	byRows [][]int
	trees  aoc.Set[aoc.Vec2]
}

func main() {
	f, err := os.Open(aoc.InputFile)
	if err != nil {
		aoc.Panicf("failed to open file: %s", err)
	}
	defer f.Close()

	g, err := input(f)
	if err != nil {
		aoc.Panicf("failed to get input: %s", err)
	}

	fmt.Println(aoc.FormatAnswers(squares(g), rotatedSquares(g)))
}

func input(r io.Reader) (grid, error) {
	g := grid{
		trees: aoc.NewSet[aoc.Vec2](),
	}

	lines := bufio.NewScanner(r)
	var y int
	for lines.Scan() {
		var row []int
		for x, cell := range lines.Bytes() {
			if cell == tree {
				g.trees.Add(aoc.Vec2{X: x, Y: y})
				row = append(row, x)
			}
		}
		y++
		g.byRows = append(g.byRows, row)
	}
	if err := lines.Err(); err != nil {
		return grid{}, fmt.Errorf("scanner: %w", err)
	}

	return g, nil
}

func squares(g grid) int {
	var res int
	for y, row := range g.byRows {
		for i, x1 := range row {
			for _, x2 := range row[i+1:] {
				l := x2 - x1
				if g.trees.Has(aoc.Vec2{X: x1, Y: y + l}) && g.trees.Has(aoc.Vec2{X: x2, Y: y + l}) {
					res++
				}
			}
		}
	}
	return res
}

func rotatedSquares(g grid) int {
	var res int
	for y1, row1 := range g.byRows {
		for _, x1 := range row1 {
			for ly, row2 := range g.byRows[y1:] {
				for _, x2 := range row2 {
					if x2 <= x1 {
						continue
					}
					lx := x2 - x1
					y2 := y1 + ly
					if g.trees.Has(aoc.Vec2{X: x1 - ly, Y: y1 + lx}) && g.trees.Has(aoc.Vec2{X: x2 - ly, Y: y2 + lx}) {
						res++
					}
				}
			}
		}
	}
	return res
}
