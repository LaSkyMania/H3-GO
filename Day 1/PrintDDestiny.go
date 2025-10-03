package main

import "fmt"

func main() {
	result := PrintDDestiny("Luffy", "Monkey")
	fmt.Println(result)
}

func PrintDDestiny(lastName string, firstName string) string {
	return fmt.Sprintf("%s D. %s", firstName, lastName)
}