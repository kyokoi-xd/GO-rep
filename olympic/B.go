package main

import "fmt"

func main() {
	var s string
	fmt.Print("Enter a string: ")
	fmt.Scan(&s)
	var count int
	temp := s[0]
	for i := 1; i < len(s); i++ {
		if s[i] == temp {
			count++
		} else {
			if count > 2 {
				fmt.Printf("%c%d", temp, count)
			} else {
				for j := 0; j < count; j++ {
					fmt.Printf("%c", temp)
				}
			}
			temp = s[i]
			count = 1
		}
	}
	if count > 2 {
		fmt.Printf("%c%d", temp, count)
	} else {
		for j := 0; j < count; j++ {
			fmt.Printf("%c", temp)
		}
	}
}
