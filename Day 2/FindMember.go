package main

import "fmt"

func main() {
	crewMembers := []string{"Luffy", "Zoro", "Nami", "Sanji"}
	index := FindMember(crewMembers, "Sanji")
	fmt.Println("Index de Sanji:", index)
}

func FindMember(members []string, name string) int {
	for i, member := range members {
		if member == name {
			return i
		}
	}
	return -1
}