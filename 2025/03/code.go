package main

import (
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
	var banks = strings.Split(input, "\n")
	// when you're ready to do part 2, remove this "not implemented" block
	if part2 {
		return part2_impl(banks)
	}
	// solve part 1 here
	return part1_impl(banks)
}

func part1_impl(banks []string) int {
	var total = 0
	for _, bank := range banks {
		total += maxBankJoltage(bank, 2)
	}
	return total
}

func part2_impl(banks []string) int {
	var total = 0
	for _, bank := range banks {
		total += maxBankJoltage(bank, 12)
	}
	return total
}

func getDigit(availableBank string, toReserve int) (int, int) {
	var digit = 0
	var digitIdx = -1

	for i := 0; i < len(availableBank)-toReserve; i++ {
		c := availableBank[i]
		d := int(c - '0')
		if d > digit {
			digit = d
			digitIdx = i
		}
	}
	return digit, digitIdx
}

func maxBankJoltage(bank string, useLimit int) int {
	var total = 0

	for i := 0; i < useLimit; i++ {
		var digit, digitIdx = getDigit(bank, useLimit-i-1)
		total = total*10 + digit
		bank = bank[digitIdx+1:]
	}
	return total
}
