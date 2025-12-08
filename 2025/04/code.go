package main

import (
	"strings"

	"github.com/jpillora/puzzler/harness/aoc"
)

type CellValue string

const (
	CellEmpty CellValue = "."
	CellRoll  CellValue = "@"
)

func main() {
	aoc.Harness(run)
}

type Map struct {
	data []string
}

func (m *Map) At(x, y int) CellValue {
	if y < 0 || y >= len(m.data) {
		return CellEmpty
	}
	row := m.data[y]
	if x < 0 || x >= len(row) {
		return CellEmpty
	}
	return CellValue(row[x])
}

func (m *Map) NeighbourCounts(x, y int) map[CellValue]int {
	counts := make(map[CellValue]int)
	directions := [][2]int{
		{-1, -1}, {0, -1}, {1, -1},
		{-1, 0}, {1, 0},
		{-1, 1}, {0, 1}, {1, 1},
	}
	for _, dir := range directions {
		nx, ny := x+dir[0], y+dir[1]
		cell := m.At(nx, ny)
		counts[cell]++
	}
	return counts
}

func (m *Map) Each(fn func(x, y int, cell CellValue)) {
	for y, row := range m.data {
		for x := range row {
			fn(x, y, m.At(x, y))
		}
	}
}

func (m *Map) Set(x, y int, value CellValue) {
	if y < 0 || y >= len(m.data) {
		return
	}
	row := []rune(m.data[y])
	if x < 0 || x >= len(row) {
		return
	}
	row[x] = rune(value[0])
	m.data[y] = string(row)
}

func parseMap(input string) Map {

	var rows = strings.Split(input, "\n")

	for idx, row := range rows {
		rows[idx] = strings.TrimSpace(row)
	}
	return Map{data: rows}
}

// on code change, run will be executed 4 times:
// 1. with: false (part1), and example input
// 2. with: true (part2), and example input
// 3. with: false (part1), and user input
// 4. with: true (part2), and user input
// the return value of each run is printed to stdout
func run(part2 bool, input string) any {
	// when you're ready to do part 2, remove this "not implemented" block

	var department Map = parseMap(input)

	if part2 {
		return part2Impl(department)
	}
	// solve part 1 here
	return part1Impl(department)
}

func part1Impl(department Map) int {
	return len(findRemovables(department))
}

func findRemovables(department Map) []struct{ x, y int } {
	var removables []struct{ x, y int }
	department.Each(func(x, y int, cell CellValue) {
		var nn = department.NeighbourCounts(x, y)

		if cell == CellRoll && nn[CellRoll] < 4 {
			removables = append(removables, struct{ x, y int }{x, y})
		}
	})

	return removables
}

func part2Impl(department Map) int {
	var count = 0

	for {
		var removables = findRemovables(department)
		if len(removables) == 0 {
			break
		}
		count += len(removables)

		for _, r := range removables {
			department.Set(r.x, r.y, CellEmpty)
		}
	}

	return count
}
