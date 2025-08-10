package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
	var name string = "John"
	fmt.Println(name)

	var age int = 20
	fmt.Println(age)

	var isStudent bool = true
	fmt.Println(isStudent)

	var num1 int32 = 10
	fmt.Println(num1)

	var float float32 = 10.5
	fmt.Println(float)

	var complex complex128 = 10.5 + 10.5i
	fmt.Println(complex)

	var runes []rune = []rune("Hello, World!")
	fmt.Println(runes)

	var bytes []byte = []byte("Hello, World!")
	fmt.Println(bytes)

	fmt.Print(len("€"))

	fmt.Print("Hello world index:")
	fmt.Println("Hello, World!"[0])

}
