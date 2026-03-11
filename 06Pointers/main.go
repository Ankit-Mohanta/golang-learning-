package main

import "fmt"

func main() {
	fmt.Println("Hello, to pointer class")

	var ptr *int = new(int)
	*ptr = 2
	fmt.Printf("Value of ptr: %v\n", *ptr)
	fmt.Printf("Address of ptr: %v\n", ptr)

	myNumber := 5
	var ptr2 = &myNumber
	fmt.Printf("Value of ptr2: %v\n", *ptr2)
	fmt.Printf("Address of ptr2: %v\n", ptr2)

	*ptr2 = *ptr2 * 10
	fmt.Printf("Value of ptr2 after modification: %v\n", *ptr2)
}