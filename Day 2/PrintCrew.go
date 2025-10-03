package main

import "fmt"

func main() {
	crew := [10]string{
		"Monkey D. Luffy",
		"Roronoa Zoro",
		"Nami",
		"Usopp",
		"Sanji",
		"Tony Tony Chopper",
		"Nico Robin",
		"Franky",
		"Brook",
		"Jinbe",
	}
	PrintCrew(crew)
}

func PrintCrew(crew [10]string) {
	for i, member := range crew {
		fmt.Printf("%d. %s\n", i+1, member)
	}
}