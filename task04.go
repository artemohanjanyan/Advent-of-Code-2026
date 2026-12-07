package main

import (
	"fmt"
)

const colors = "roygbv"

func solve(instruction string) int {
	n := len(instruction)
	arr := []rune(instruction)
	for i := range n {
		var rec func(int) bool
		rec = func(j int) bool {
			//fmt.Println(i, j, string(arr))
			if j >= n {
				return true
			}
			if j <= i {
				if instruction[j] == '?' {
					for _, c := range colors {
						arr[j] = c
						if rec(j + 1) {
							return true
						}
					}
					return false
				} else {
					return rec(j+1)
				}
			} else {
				if instruction[j] == '?' {
					arr[j] = arr[j - i - 1]
				}
				if arr[j] != arr[j - i - 1] {
					return false
				}
				return rec(j + 1)
			}
		}
		if rec(0) {
			return i + 1
		}
	}
	panic("tried all combinations and failed")
}

func main() {
	var instruction string
	var ans int
	for {
		_, err := fmt.Scan(&instruction)
		if err != nil {
			break
		}
		ans += solve(instruction)
		//fmt.Println(solve(instruction))
	}
	fmt.Println(ans)
}
