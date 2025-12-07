package main

import (
	"strconv"
	"strings"

	"github.com/jpillora/puzzler/harness/aoc"
)

func main() {
	aoc.Harness(run)
}

type Range struct {
	Start int
	End   int
}

// on code change, run will be executed 4 times:
// 1. with: false (part1), and example input
// 2. with: true (part2), and example input
// 3. with: false (part1), and user input
// 4. with: true (part2), and user input
// the return value of each run is printed to stdout
func run(part2 bool, input string) any {

	var ranges = parse(input)
	// when you're ready to do part 2, remove this "not implemented" block
	if part2 {
		return "not implemented"
	}
	// solve part 1 here
	return part1_impl(ranges)
}

func part1_impl(ranges []Range) int {
	total := 0
	for _, r := range ranges {
		for i := r.Start; i <= r.End; i++ {
			var numStr = strconv.Itoa(i)
			var numLen = len(numStr)
			if numStr[:numLen/2] == numStr[numLen/2:] {
				total += i
			}
		}
	}
	return total
}

func parse(input string) []Range {
	var ranges []Range
	for _, rangeS := range strings.Split(input, ",") {
		var bordersS = strings.Split(strings.TrimSpace(rangeS), "-")

		var start, _ = strconv.Atoi(bordersS[0])
		var end, _ = strconv.Atoi(bordersS[1])
		ranges = append(ranges, Range{
			Start: start,
			End:   end,
		})
	}
	return ranges
}
