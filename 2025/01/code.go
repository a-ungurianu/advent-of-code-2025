package main

import (
	"strconv"
	"strings"

	"github.com/jpillora/puzzler/harness/aoc"
)

func main() {
	aoc.Harness(run)
}

// on code change, run will be executed 4 times:
// 1. with: false (part1), and example input
// 2. with: true (part2), and example input
// 3. with: false (part1), and user input
// 4. with: true (part2), and user input
// the return value of each run is printed to stdout
func run(part2 bool, input string) any {
	turns_s := strings.Split(input, "\n")

	var rotations []int

	for _, s := range turns_s {
		var v, _ = strconv.Atoi(s[1:])
		if s[0] == 'L' {
			v = -v
		}
		rotations = append(rotations, v)
	}

	if part2 {
		return part2_impl(rotations)
	}
	return part1_impl(rotations)
}

func part2_impl(rotations []int) int {
	var position = 50

	var count = 0
	for _, r := range rotations {

		if r > 0 {
			var next_pos_total = position + r
			count += next_pos_total / 100
		} else {
			var position_mirrored = pos_mod(100-position, 100)
			var next_pos_total = position_mirrored + -r
			count += next_pos_total / 100
		}
		position = pos_mod(position+r, 100)
	}
	return count
}

func part1_impl(rotations []int) int {
	var position = 50

	var count = 0
	for _, r := range rotations {
		position = pos_mod(position+r, 100)
		if position == 0 {
			count++
		}
	}

	return count

}

func pos_mod(a, b int) int {
	mod := a % b
	if mod < 0 {
		mod += b
	}
	return mod
}
