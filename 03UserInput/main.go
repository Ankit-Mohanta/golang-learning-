package main

import "fmt"
import "bufio"
import "os"

func main() {
	welcome := "Welcome to Go programming!"
	fmt.Println(welcome)

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Please enter your name:\n ")

	// comma ok syntax | comma err syntax
	name, _ := reader.ReadString('\n')
	fmt.Printf("Hello, %s!", name)
	fmt.Printf("Type of this input is %T\n", name)
}