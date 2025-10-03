package main

import "fmt"

func main() {
	crewMembers := [10]string{"Luffy", "Zoro", "Nami", "Usopp", "Sanji", "Chopper", "Robin", "Franky", "Brook", "Jinbe"}
	fmt.Println(crewMembers)
	reversedCrew := ReverseCrews(crewMembers)
	fmt.Println(reversedCrew)
}

func ReverseCrews(crew [10]string) [10]string {
	for i, j := 0, len(crew)-1; i < j; i, j = i+1, j-1 {
		crew[i], crew[j] = crew[j], crew[i]
	}
	return crew
}