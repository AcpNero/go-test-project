package main

import (
	"fmt"
	"test-project/calculator"
	"test-project/utils"
)

func main() {
	fmt.Println("Welcome to the Go Test Project!")
	
	// Demonstrate calculator functionality
	result := calculator.Add(10, 5)
	fmt.Printf("10 + 5 = %d\n", result)
	
	result = calculator.Multiply(3, 4)
	fmt.Printf("3 * 4 = %d\n", result)
	
	// Demonstrate utility functions
	greeting := utils.Greet("World")
	fmt.Println(greeting)
	
	// Demonstrate string operations
	reversed := utils.ReverseString("Hello")
	fmt.Printf("Reversed 'Hello': %s\n", reversed)
}
