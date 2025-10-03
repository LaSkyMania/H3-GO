package main

import "fmt"

func main() {
	keys := []string{
		"7992739871",
		"1234567812345670",
		"9025565694970785",
		"235110484095009",
	}
	for _, key := range keys {
		var res string
		if len(key) < 10 || len(key) > 16 {
			res = "invalide (longueur incorrecte)"
		} else if isValidKey(key) {
			res = "valide"
		} else {
			res = "invalide"
		}
		fmt.Println(key + " est " + res)
	}
	fmt.Println("-----")
	for _, key := range keys {
		var res string = generateLuhnKey(key)
		fmt.Println(key + " + " + res + " -> " + key + res)
	}
}

func isValidKey(key string) bool {
	sum := 0
	double := false

	for i := len(key) - 1; i >= 0; i-- {
		digit := int(key[i] - '0')
		if double {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
		double = !double
	}

	return sum%10 == 0
}

func generateLuhnKey(key string) string {
	sum := 0
	double := true

	for i := len(key) - 1; i >= 0; i-- {
		digit := int(key[i] - '0')
		if double {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
		double = !double
	}

	checkDigit := (10 - (sum % 10)) % 10
	return fmt.Sprintf("%d", checkDigit)
}