package main

import "fmt"

func main() {
	crewMembers := []string{"Luffy", "Zoro", "Nami", "Sanji"}
	count := CountMembersWithLength(crewMembers, 4)
	fmt.Println("Nombre de membres avec une longueur de 4 caractères:", count)
}

func CountMembersWithLength(members []string, length int) int {
	count := 0
	for _, member := range members {
		if len(member) == length {
			count++
		}
	}
	return count
}