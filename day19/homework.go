package main

import "fmt"

func main() {
	var s, t string
	fmt.Scan(&s, &t)
	fmt.Println(validAnagram(s, t))
	char, ok := firstUniqChar(s)
	if ok {
		fmt.Printf("%c, %v\n", char, ok)
	} else {
		fmt.Println(0, ok)
	}
}

func validAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	counts := make(map[rune]int)
	for _, char := range s {
		counts[char]++
	}
	for _, char := range t {
		if counts[char] == 0 {
			return false
		}
		counts[char]--
	}
	return true
}

func firstUniqChar(s string) (rune, bool) {
	counts := make(map[rune]int)
	for _, char := range s {
		counts[char]++
	}
	for _, char := range s {
		if counts[char] == 1 {
			return char, true
		}
	}
	return 0, false
}
