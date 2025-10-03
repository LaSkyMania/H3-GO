package main

import "fmt"

func main() {
	crewMembers := []string{"Luffy", "Zoro", "Nami"}
	fmt.Println(crewMembers)
	crewMembers = AddMember(crewMembers, "Sanji")
	fmt.Println(crewMembers)
}

func AddMember(members []string, newMember string) []string {
	return append(members, newMember)
}