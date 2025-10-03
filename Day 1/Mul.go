package main

import "fmt"

func main() {
	var nb1 int = 7
	var nb2 int = 6
	res := Mul(nb1, nb2)

	fmt.Printf("%d\n", res)
}

func Mul(a int, b int) int {
	return a * b
}