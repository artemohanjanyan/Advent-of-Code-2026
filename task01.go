package main

import (
	"cmp"
	"fmt"
	"slices"
)

type Pair struct {
	frequency int
	id        int
}

func main() {
	frequencies := make(map[int]int)
	var x int
	for _, err := fmt.Scan(&x); err == nil; _, err = fmt.Scan(&x) {
		frequencies[x]++
	}

	var frequencyArray []Pair = make([]Pair, len(frequencies))
	i := 0
	for k, v := range frequencies {
		frequencyArray[i] = Pair{frequency: v, id: k}
		i++
	}
	slices.SortFunc(frequencyArray, func(x, y Pair) int {
		return cmp.Or(
			cmp.Compare(x.frequency, y.frequency),
			cmp.Compare(x.id, y.id),
		)
	})

	n := len(frequencyArray)
	ans := frequencyArray[n-1].id * frequencyArray[n-2].id * frequencyArray[n-3].id
	fmt.Println(ans)
	ans2 := frequencyArray[0].id * frequencyArray[1].id * frequencyArray[2].id
	fmt.Println(ans2)
}
