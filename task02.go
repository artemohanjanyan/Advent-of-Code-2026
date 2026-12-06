package main

import (
	"cmp"
	"fmt"
	"slices"
)

func char_num(c rune) int {
	switch c {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	default:
		return -1
	}
}

func solve(s string) int {
	currentI := 0

	for _, c := range s {
		num := char_num(c)
		di := (num - currentI%6 + 6) % 6
		if di == 0 {
			di = 6
		}
		currentI += di
	}

	return currentI
}

func main() {
	var s string
	fmt.Scan(&s)

	fmt.Println(solve(s))

	sSortedRunes := []rune(s)
	slices.SortFunc(sSortedRunes, func(x, y rune) int {
		return cmp.Compare((-char_num(x)+6)%6, (-char_num(y)+6)%6)
	})
	sSorted := string(sSortedRunes)

	fmt.Println(solve(sSorted))
}
