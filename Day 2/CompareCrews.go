package main

import "fmt"

func main() {
	crew1 := []string{"Luffy", "Zoro", "Sanji"}
	crew2 := []string{"Luffy", "Zoro", "Sanji"}
	isEqual := CompareCrews(crew1, crew2)
	fmt.Println("Les équipages sont-ils identiques ?", isEqual)
}

func CompareCrews(crew1, crew2 []string) bool {
	if len(crew1) != len(crew2) {
		return false
	}
	for i := range crew1 {
		if crew1[i] != crew2[i] {
			return false
		}
	}
	return true
}