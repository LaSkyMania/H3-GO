package main

import "fmt"

func main() {
	var nb int = 42
	res := ReturnConversion(nb)

	fmt.Printf("%.3f\n", res)
}

func ReturnConversion(n int) float64 {
	return float64(n)
}