package utils

import "strings"

// Greet returns a greeting message
func Greet(name string) string {
	return "Hello, " + name + "!"
}

// ReverseString returns the reversed version of the input string
func ReverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// IsEven checks if a number is even
func IsEven(n int) bool {
	return n%2 == 0
}

// CapitalizeWords capitalizes the first letter of each word
func CapitalizeWords(s string) string {
	return strings.Title(strings.ToLower(s))
}
