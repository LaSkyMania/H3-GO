package main

import "fmt"

func main() {
	var nb1 int = 100
	var nb2 int = 58
	res := Sub(nb1, nb2)

	fmt.Printf("%d\n", res)
}

func Sub(a int, b int) int {
	return a - b
}