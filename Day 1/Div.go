package main

import "fmt"

func main() {
	var nb1 int = 210
	var nb2 int = 5
	res := Div(nb1, nb2)

	fmt.Printf("%.3f\n", res)
}

func Div(a int, b int) float64 {
	if(b == 0) {
		return -1
	}
	return float64(a) / float64(b)
}