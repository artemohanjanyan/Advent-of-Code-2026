package main

import (
	"fmt"
)

func main() {
	var forest []string
	var s string
	for {
		_, err := fmt.Scan(&s)
		if err != nil {
			break
		}
		forest = append(forest, s)
	}

	n := len(forest)
	m := len(forest[0])

	ans := 0
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			if forest[i][j] == '#' {
				for i2 := i + 1; i2 < n; i2++ {
					j2 := j + i2 - i
					if j2 < m {
						i1, j1 := i, j2
						i3, j3 := i2, j
						if forest[i1][j1] == '#' && forest[i2][j2] == '#' && forest[i3][j3] == '#' {
							ans++
						}
					}
				}
			}
		}
	}
	fmt.Println(ans)

	ans = 0
	for i1 := 0; i1 < n; i1++ {
		for j1 := 0; j1 < m; j1++ {
			if forest[i1][j1] == '#' {
				for i2 := 0; i2 < n; i2++ {
					for j2 := 0; j2 < m; j2++ {
						if !(i1 == i2 && j1 == j2) && forest[i2][j2] == '#' {
							di, dj := i2-i1, j2-j1
							i3, j3 := i1-dj, j1+di
							i4, j4 := i3+di, j3+dj
							if i3 >= 0 && i4 >= 0 && j3 >= 0 && j4 >= 0 &&
								i3 < n && i4 < n && j3 < m && j4 < m &&
								forest[i3][j3] == '#' && forest[i4][j4] == '#' {
								ans++
							}
						}
					}
				}
			}
		}
	}
	fmt.Println(ans / 4)
}
