package main

import (
	"fmt"
)

const colors = "roygbv"

func solve(instruction string) int {
	n := len(instruction)
	for i := range n {
		outerFlag := true
		for j := range i + 1 {
			var c byte
			innerFlag := true
			if instruction[j] == '?' {
				for k := j + i + 1; k < n; k += i + 1 {
					if instruction[k] != '?' {
						if c == 0 {
							c = instruction[k]
						} else if c != instruction[k] {
							innerFlag = false
							break
						}
					}
				}
			} else {
				for k := j + i + 1; k < n; k += i + 1 {
					if instruction[k] != '?' && instruction[k] != instruction[j] {
						innerFlag = false
						break
					}
				}
			}
			if !innerFlag {
				outerFlag = false
				break
			}
		}
		if outerFlag {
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
