package main

import "fmt"

func main() {
	var n, m, count int
	fmt.Print("white=")
	fmt.Scan(&n)
	fmt.Print("black=")
	fmt.Scan(&m)

	for n > 0 && m > 0 && n+m >= 3 {
		if n > m {
			n = n - 2
			m = m - 1
			count++
		} else {
			n = n - 1
			m = m - 2
			count++
		}
	}
	fmt.Printf("count=%d\n", count)
}
