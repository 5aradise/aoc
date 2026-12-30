package aoc

import (
	"errors"
	"fmt"
	"iter"
	"maps"
	"slices"
	"strconv"
	"strings"
)

type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 |
		~complex64 | ~complex128
}

type Vec2 struct {
	X, Y int
}

func ParseVec2(s string) (Vec2, error) {
	s = strings.Trim(s, "()[]")
	sx, sy, ok := strings.Cut(s, ",")
	if !ok {
		return Vec2{}, errors.New("can't find comma separator between X and Y")
	}
	x, err := strconv.Atoi(sx)
	if err != nil {
		return Vec2{}, fmt.Errorf("invalid X number: %w", err)
	}
	y, err := strconv.Atoi(sy)
	if err != nil {
		return Vec2{}, fmt.Errorf("invalid Y number: %w", err)
	}
	return Vec2{x, y}, nil
}

func (v Vec2) Mul(a int) Vec2 {
	return Vec2{v.X * a, v.Y * a}
}

func (v Vec2) Div(a int) Vec2 {
	return Vec2{v.X / a, v.Y / a}
}

func (v Vec2) Add(dv Vec2) Vec2 {
	return Vec2{v.X + dv.X, v.Y + dv.Y}
}

func (v Vec2) Sub(dv Vec2) Vec2 {
	return Vec2{v.X - dv.X, v.Y - dv.Y}
}

func (v Vec2) Equal(other Vec2) bool {
	return v.X == other.X && v.Y == other.Y
}

func (v Vec2) RotateRight() Vec2 {
	return Vec2{-v.Y, v.X}
}

func (v Vec2) RotateLeft() Vec2 {
	return Vec2{v.Y, -v.X}
}

func (v Vec2) String() string {
	return fmt.Sprintf("(%d,%d)", v.X, v.Y)
}

type Set[T comparable] struct {
	data map[T]struct{}
}

func NewSet[T comparable](value ...T) Set[T] {
	data := make(map[T]struct{}, len(value))
	for _, v := range value {
		data[v] = struct{}{}
	}
	return Set[T]{data}
}

func (s Set[T]) Add(value T) bool {
	pre := len(s.data)
	s.data[value] = struct{}{}
	return len(s.data) != pre
}

func (s Set[T]) Has(value T) bool {
	_, ok := s.data[value]
	return ok
}

func (s Set[T]) Delete(value T) bool {
	pre := len(s.data)
	delete(s.data, value)
	return len(s.data) != pre
}

func (s Set[T]) Values() iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range s.data {
			if !yield(v) {
				return
			}
		}
	}
}

func (s Set[T]) Len() int {
	return len(s.data)
}

func (s Set[T]) ToSlice() []T {
	return slices.AppendSeq(make([]T, 0, len(s.data)), maps.Keys(s.data))
}

func (s Set[T]) Clone() Set[T] {
	return Set[T]{maps.Clone(s.data)}
}

type Map[T any] struct {
	data   []T
	length int
}

func NewMap[T any](length, height int) Map[T] {
	return Map[T]{
		data:   make([]T, length*height),
		length: length,
	}
}

func NewMapFromSlice[T any](sl []T, length int) Map[T] {
	return Map[T]{
		data:   sl,
		length: length,
	}
}

func (m Map[T]) Get(pos Vec2) T {
	return m.data[pos.Y*m.length+pos.X]
}

func (m Map[T]) Set(pos Vec2, v T) {
	m.data[pos.Y*m.length+pos.X] = v
}

func (m Map[T]) IsIn(pos Vec2) bool {
	return m.IsInX(pos.X) && m.IsInY(pos.Y)
}

func (m Map[T]) IsInX(x int) bool {
	return 0 <= x && x < m.length
}

func (m Map[T]) IsInY(y int) bool {
	return 0 <= y && y < len(m.data)/m.length
}

func (m Map[T]) Positions() iter.Seq2[Vec2, T] {
	return func(yield func(Vec2, T) bool) {
		for i, v := range m.data {
			if !yield(Vec2{i % m.length, i / m.length}, v) {
				return
			}
		}
	}
}

func (m Map[T]) Copy() Map[T] {
	cp := make([]T, len(m.data))
	copy(cp, m.data)
	return NewMapFromSlice(cp, m.length)
}

func (m Map[T]) Show() {
	for i := range len(m.data) / m.length {
		s := fmt.Sprintf("%v", m.data[i*m.length:(i+1)*m.length])
		fmt.Println(s[1 : len(s)-1])
	}
}
