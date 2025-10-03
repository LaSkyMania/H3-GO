package main

import "fmt"

func main() {
	fmt.Println(ToLower("DISCRETION"))
}

func ToLower(s string) string {
	result := ""
	for _, char := range s {
		if char >= 'A' && char <= 'Z' {
			char += 'a' - 'A'
		}
		result += string(char)
	}
	return result
}