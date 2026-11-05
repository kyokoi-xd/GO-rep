package main

import "fmt"

func main() {
	var total float64
	amount, err := paintNeeded(4.2, -3.0)
	total += amount
	fmt.Println(err)
	fmt.Printf("%0.2f liters needed\n", amount)
}

func paintNeeded(width, height float64) (float64, error) {
	if width < 0 {
		return 0, fmt.Errorf("a width of %0.2f is invalid", width)
	}
	if height < 0 {
		return 0, fmt.Errorf("a height of %0.2f is invalid", height)
	}
	area := width * height
	paint := area / 10.0
	return paint, nil
}
