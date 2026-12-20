package main

import (
	"fmt"
	"slices"
)

type ButtonType int

const (
	ButtonAppend ButtonType = iota
	ButtonMul
	ButtonDiv
	ButtonReplace
	ButtonOct
	ButtonBksp
)

type Button struct {
	t ButtonType
	a int
	b int
}

func replace(num, a, b int) int {
	if num < 10 && num == a {
		return b
	}
	if num < 10 {
		return num
	}
	rec1 := replace(num/10, a, b)
	rec2 := replace(num%10, a, b)
	return rec1*10 + rec2
}

func oct(num int) int {
	res := 0
	mul := 1
	for num != 0 {
		digit := num % 8
		res += digit * mul
		mul *= 10
		num /= 8
	}
	return res
}

func press(button Button, display int) int {
	switch button.t {
	case ButtonAppend:
		return display*10 + button.a
	case ButtonMul:
		return display * button.a
	case ButtonDiv:
		return display / button.a
	case ButtonReplace:
		return replace(display, button.a, button.b)
	case ButtonOct:
		return oct(display)
	case ButtonBksp:
		return display / 10
	default:
		return -1
	}
}

func solve2(buttons []Button, results *map[int]bool, display int) {
	if display > 9999 || (*results)[display] {
		return
	}
	(*results)[display] = true

	for _, button := range buttons {
		solve2(buttons, results, press(button, display))
	}
}

func main() {
	// [9] [*9] [/2] [1->9] [oct] [bksp]
	/*
		buttons := [...]Button{
			{t: ButtonAppend, a: 9},
			{t: ButtonMul, a: 9},
			{t: ButtonDiv, a: 2},
			{t: ButtonReplace, a: 1, b: 9},
			{t: ButtonOct},
			{t: ButtonBksp},
		}
	*/

	// [*6] [1->9] [9] [3] [0->4] [oct] [bksp] [/3] [*5]
	buttons := [...]Button{
		{t: ButtonMul, a: 6},
		{t: ButtonReplace, a: 1, b: 9},
		{t: ButtonAppend, a: 9},
		{t: ButtonAppend, a: 3},
		{t: ButtonReplace, a: 0, b: 4},
		{t: ButtonOct},
		{t: ButtonBksp},
		{t: ButtonDiv, a: 3},
		{t: ButtonMul, a: 5},
	}

	var results []int

	for _, b1 := range buttons {
		//fmt.Println(b1, press(b1, 0))
		results = append(results, press(b1, 0))
		for _, b2 := range buttons {
			//fmt.Println(b1, b2, press(b2, press(b1, 0)))
			results = append(results, press(b2, press(b1, 0)))
			for _, b3 := range buttons {
				//fmt.Println(b1, b2, b3, press(b3, press(b2, press(b1, 0))))
				results = append(results, press(b3, press(b2, press(b1, 0))))
			}
		}
	}

	slices.Sort(results)

	ans := 0
	for i, res := range results {
		if i == 0 || results[i-1] != res {
			ans += res
		}
	}

	fmt.Println(ans)

	results2 := map[int]bool{}
	solve2(buttons[:], &results2, 0)
	ans = 0
	for res := range results2 {
		ans += res
	}
	fmt.Println(ans)
}
