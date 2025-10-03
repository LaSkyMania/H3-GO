package utils

import "unicode"

func ValidateLuhn(number string) bool {
	var sum int
	var alt bool
	for i := len(number) - 1; i >= 0; i-- {
		r := rune(number[i])
		if !unicode.IsDigit(r) {
			return false
		}
		n := int(r - '0')
		if alt {
			n *= 2
			if n > 9 {
				n -= 9
			}
		}
		sum += n
		alt = !alt
	}
	return sum%10 == 0
}

func MaskCard(number string) string {
	if len(number) <= 4 {
		return number
	}
	masked := ""
	for i := 0; i < len(number)-4; i++ {
		masked += "*"
	}
	return masked + number[len(number)-4:]
}
