package main

import "fmt"

func main() {
	var nb float64 = 42.7
	PrintConversion(nb)
}

func PrintConversion(n float64) {
	fmt.Print(int(n))
}