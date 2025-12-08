package main

import (
	"slices"
	"strconv"
	"strings"

	"github.com/jpillora/puzzler/harness/aoc"
)

func main() {
	aoc.Harness(run)
}

type IngredientId uint64

// on code change, run will be executed 4 times:
// 1. with: false (part1), and example input
// 2. with: true (part2), and example input
// 3. with: false (part1), and user input
// 4. with: true (part2), and user input
// the return value of each run is printed to stdout
func run(part2 bool, input string) any {
	ranges, ingredients := parseInput(input)

	// when you're ready to do part 2, remove this "not implemented" block
	if part2 {
		return part2_impl(ranges)
	}
	// solve part 1 here

	return part1_impl(ranges, ingredients)
}

func part1_impl(ranges []Interval, ingredients []IngredientId) int {
	freshCount := 0
	for _, ingredient := range ingredients {
		if isFreshIngredient(ingredient, ranges) {
			freshCount++
		}
	}

	return freshCount
}

func isFreshIngredient(ingredient IngredientId, ranges []Interval) bool {
	for _, r := range ranges {
		if ingredient >= r.Start && ingredient <= r.End {
			return true
		}
	}
	return false
}

type Interval struct {
	Start IngredientId
	End   IngredientId
}

type IntervalBorder struct {
	Position IngredientId
	IsStart  bool
}

func part2_impl(ranges []Interval) uint64 {
	var borders []IntervalBorder
	for _, r := range ranges {
		borders = append(borders, IntervalBorder{Position: r.Start, IsStart: true})
		borders = append(borders, IntervalBorder{Position: r.End, IsStart: false})
	}

	slices.SortFunc(borders, func(a, b IntervalBorder) int {
		if a.Position < b.Position {
			return -1
		} else if a.Position > b.Position {
			return 1
		} else {
			if a.IsStart && !b.IsStart {
				return -1
			} else if !a.IsStart && b.IsStart {
				return 1
			} else {
				return 0
			}
		}
	})

	var freshCount uint64 = 0
	var lastPos IngredientId = borders[0].Position
	activeIntervals := 1
	for _, border := range borders[1:] {

		if activeIntervals == 0 && border.IsStart {
			lastPos = border.Position
		}

		if border.IsStart {
			activeIntervals += 1
		} else {
			activeIntervals -= 1
		}
		if activeIntervals == 0 {
			freshCount += uint64(border.Position - lastPos + 1)
		}
	}

	return freshCount
}

func parseInput(input string) ([]Interval, []IngredientId) {
	parts := strings.Split(input, "\n\n")

	intervalStrs := strings.Split(parts[0], "\n")
	ingredientStrs := strings.Split(parts[1], "\n")

	var intervals []Interval
	for _, line := range intervalStrs {
		bounds := strings.Split(line, "-")
		start, _ := strconv.ParseUint(bounds[0], 10, 64)
		end, _ := strconv.ParseUint(bounds[1], 10, 64)
		intervals = append(intervals, Interval{Start: IngredientId(start), End: IngredientId(end)})
	}

	var ingredients []IngredientId
	for _, line := range ingredientStrs {
		val, _ := strconv.ParseUint(line, 10, 64)
		ingredients = append(ingredients, IngredientId(val))
	}

	return intervals, ingredients
}
