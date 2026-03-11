package main
import "fmt"

// Capital "L" means this variable is exported and can be accessed from other packages or simply, it is a public variable. If it was small "l", it would be unexported and can only be accessed within the same package, which means it is a private variable.
const LoginURL string = "http://localhost:8080/login"

func main() {
	var x int = 5
	var y string = "Hello, World!"
	fmt.Println(x)
	fmt.Println(y)
	fmt.Printf("Variable, %d is type of %T\n", y, y)
	fmt.Printf("Variable, %s is type of %T\n", x, x)

	// no var style
	a := 10
	b := "Go is awesome!"
	fmt.Println(a)
	fmt.Println(b)
	fmt.Printf("Variable, %d is type of %T\n", a, a)
	fmt.Printf("Variable, %s is type of %T\n", b, b)
}