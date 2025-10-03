package main

import "fmt"

func main() {
	candidates := []string{
		"Monkey D. Luffy",
		"Shanks",
		"Nami",
		"Buggy",
		"Roronoa Zoro",
		"Sanji",
		"Dracule Mihawk",
		"Tony Tony Chopper",
		"Brook",
		"Kaido",
	}
	GetNakamaMembers(candidates)
}

func GetNakamaMembers(candidates []string) []string {
	crew := []string{}
	fmt.Println("Nakama Members:")
	for i, candidate := range candidates {
		if candidate == "Monkey D. Luffy" || candidate == "Roronoa Zoro" || candidate == "Nami" || candidate == "Usopp" || candidate == "Sanji" || candidate == "Tony Tony Chopper" || candidate == "Nico Robin" || candidate == "Franky" || candidate == "Brook" || candidate == "Jinbe" {
			fmt.Printf("Index %d: %s\n", i, candidate)
			crew = append(crew, candidate)
		}
	}
	return crew
}