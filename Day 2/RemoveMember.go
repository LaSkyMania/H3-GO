package main

import "fmt"

func main() {
	crewMembers := []string{"Luffy", "Zoro", "Nami", "Sanji"}
	fmt.Println(crewMembers)
	crewMembers = RemoveMember(crewMembers, 2)
	fmt.Println(crewMembers)
}

func RemoveMember(members []string, oldMember int) []string {
	return append(members[:oldMember], members[oldMember+1:]...)
}