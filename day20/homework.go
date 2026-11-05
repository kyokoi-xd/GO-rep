package main

import "fmt"

func main() {
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	result := countEven(nums)
	fmt.Printf("Number of even numbers: %d\n", result)

	duplicate := containsDuplicate(nums)
	fmt.Printf("Contains duplicate: %t\n", duplicate)
}

func countEven(nums []int) int {
	count := 0

	for _, num := range nums {
		if num%2 == 0 {
			count++
		}
	}
	return count
}

func containsDuplicate(nums []int) bool {
	seen := make(map[int]bool)
	for _, num := range nums {
		if seen[num] {
			return true
		}
		seen[num] = true
	}
	return false
}
