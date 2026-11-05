package main

import "fmt"

func main() {
	fmt.Print(twoSum([]int{2, 7, 11, 15}, 9))
}

func twoSum(nums []int, target int) []int {
	seen := make(map[int]int)

	for i, num := range nums {
		temp := target - num
		if tempIndex, ok := seen[temp]; ok {
			return []int{tempIndex, i}
		}
		seen[num] = i
	}

	return []int{}
}
