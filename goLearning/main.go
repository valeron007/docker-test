package main

import "fmt"

var name string

const PI = 3.1415926

func main() {
	var num1 int64 = 15
	var num2 int = 23
	var t string
	var b bool
	t = "Hello World"
	fmt.Printf("type=%T\t t=%v\n", t, t)
	fmt.Printf("type=%T\t t=%v\n", b, b)
	fmt.Printf("type=%T\t t=%v\n", name, name)

	if true != b {
		fmt.Println(b)
	}

	if name == "" {
		fmt.Printf("ddddd\n")
	}

	fmt.Printf("type=%T\t t=%v\n", PI, PI)
	fmt.Println(num1 + int64(num2))
}
