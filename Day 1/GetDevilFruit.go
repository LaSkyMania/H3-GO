package main

import (
	"fmt"
	"os"
)

func main() {
	name, power, color, owner := GetDevilFruit("Mera mera no mi", "Contrôle du feu", "Rouge", "Sabo")
	fmt.Print("Nom: ", name + "\n")
	fmt.Print("Pouvoir: ", power + "\n")
	fmt.Print("Couleur: ", color + "\n")
	fmt.Print("Propriétaire: ", owner + "\n")
}

func GetDevilFruit(name string, power string, color string, owner string) (string, string, string, string) {
	if name == "" || power == "" || color == "" || owner == "" {
		fmt.Println("Error")
		os.Exit(1)
	}
	name = ToUpper(name)
	return name, power, color, owner
}

func ToUpper(s string) string {
	result := ""
	for _, char := range s {
		if char >= 'a' && char <= 'z' {
			char -= 'a' - 'A'
		}
		result += string(char)
	}
	return result
}