package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Point struct {
	x, y int
}

func main() {
	graph := map[int][]int{}

	var to_string string
	var from int
	for {
		_, err := fmt.Scan(&from)
		if err != nil {
			break
		}
		fmt.Scan(&to_string)
		to_string_parts := strings.Split(to_string, ",")
		for _, to_str := range to_string_parts {
			to, _ := strconv.Atoi(to_str)
			graph[from] = append(graph[from], to)
			graph[to] = append(graph[to], from)
		}
	}

	var queue []int
	visited := map[int]bool{}
	for from, to := range graph {
		if len(to) == 2 {
			queue = append(queue, from)
			visited[from] = true
		}
	}

	last := -1
	for len(queue) > 0 {
		next := queue[0]
		queue = queue[1:]
		last = next
		for _, to := range graph[next] {
			if !visited[to] {
				queue = append(queue, to)
				visited[to] = true
			}
		}
	}
	fmt.Println(last)

	// Part 2

	var zero int
	for from, to := range graph {
		if len(to) == 2 {
			zero = from
			break
		}
	}

	//fmt.Println(zero)

	coords := map[int]Point{}
	coords[zero] = Point{0, 0}
	one_zero := graph[zero][0]

	prev := zero
	next := one_zero
	row := []int{zero}
	for {
		row = append(row, next)
		prev_coord := coords[prev]
		next_coord := Point{prev_coord.x + 1, prev_coord.y}
		coords[next] = next_coord
		if len(graph[next]) != 3 {
			break
		}
		prev = next
		for _, to := range graph[next] {
			if _, ok := coords[to]; len(graph[to]) <= 3 && !ok {
				next = to
				break
			}
		}
	}

	//fmt.Println(coords)

	for len(coords) != len(graph) {
		//fmt.Println(len(coords), len(graph))
		var next_row []int
		for _, point := range row {
			point_coord := coords[point]
			for _, to := range graph[point] {
				if _, ok := coords[to]; !ok {
					to_coord := Point{point_coord.x, point_coord.y + 1}
					coords[to] = to_coord
					next_row = append(next_row, to)
					break
				}
			}
		}
		row = next_row
	}
	// Convert to answer using pen and paper
	fmt.Println(coords[1], coords[2], coords[3], coords[2026])
}
