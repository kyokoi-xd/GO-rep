package main

import "fmt"

type Query struct {
	x int
	s int
}

func main() {
	var n int
	fmt.Scan(&n)

	a := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&a[i])
	}
	var q int
	fmt.Scan(&q)

	queries := make([]Query, q)
	for i := 0; i < q; i++ {
		fmt.Scan(&queries[i].x, &queries[i].s)
		fmt.Println(queries[i].x, queries[i].s)
	}

	for i := 0; i < q; i++ {
		result := solve(a, queries[i].x, queries[i].s)
		fmt.Println(result)
	}
}

func solve(a []int, x int, s int) int {
	var sum int
	n := len(a)
	pos := x - 1

	sum = a[pos]

	if sum >= s {
		return 0
	}

	for r := 1; r < n; r++ {
		left := pos - r
		right := pos + r

		if left >= 0 {
			sum += a[left]
		}
		if right < n {
			sum += a[right]
		}
		if sum >= s {
			return r
		}
	}
	return -1
}
