package main

import "fmt"

func main() {
	var nb1 int = 32
	var nb2 int = 10
	res := Add(nb1, nb2)

	fmt.Printf("%d\n", res)
}

func Add(a int, b int) int {
	return a + b
}