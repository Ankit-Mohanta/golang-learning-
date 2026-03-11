package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	println("Hello, World!")

	input, _ := bufio.NewReader(os.Stdin).ReadString('\n')

	fmt.Println("Thanks for yourtime, ", input)

	floatValue, err := strconv.ParseFloat(strings.TrimSpace(input), 64)
	if err != nil {
		fmt.Println("Error parsing float:", err)
		return
	} else {	
		fmt.Printf("The float value is: %f\n", floatValue)
	}
}