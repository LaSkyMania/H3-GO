package main

import "os"

func main() {
	PrintRevAlpha()
}

func my_putchar(char rune) {
	os.Stdout.Write([]byte(string(char)))
}

func PrintRevAlpha() {
	for char := 'z'; char >= 'a'; char-- {
		my_putchar(char)
	}
	my_putchar('\n')
}