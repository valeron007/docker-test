package main

import (
	"fmt"
)

/*
Функции

*/

func main() {
	Greet()
	PersonGreet("Valeron")
	FigGreet("Valeron", "Andryuschenko")
	fmt.Printf("summa:%d\n", summ(2, 4))
	summa, multiple := SumAndMultiple(2, 4)
	fmt.Printf("summa:%d\tmultiple:%d\n", summa, multiple)
	_, multiple64 := NameSumAndMultiple(3, 4)
	fmt.Printf("multiple:%d\n", multiple64)
	//func as value
	var multiplier func(x, y int) int
	multiplier = func(x, y int) int {
		return x * y
	}
	fmt.Println(multiplier(2, 5))
	divieder := func(x, y int) int {
		return x / y
	}
	fmt.Printf("divieder:%d\n", divieder(6, 3))

	sumFunc := func(x, y int) int {
		return x + y
	}

	subtractFunc := func(x, y int) int {
		return x - y
	}

	fmt.Printf("suma:%d\n", calculate(10, 4, sumFunc))
	fmt.Printf("subtractFunc:%d\n", calculate(10, 4, subtractFunc))

	fmt.Printf("devider:%d\n", createDevider(4)(5))
}

func createDevider(divider int) func(x int) int {
	dividerFunc := func(x int) int {
		return x * divider
	}
	return dividerFunc
}

func calculate(x, y int, action func(x, y int) int) int {
	return action(x, y)
}

func NameSumAndMultiple(a, b int) (sum int64, multiple int64) {
	sum = int64(a + b)
	multiple = int64(a * b)
	return
}

func SumAndMultiple(a, b int) (int, int) {
	return a + b, a * b
}

func summ(a, b int) int {
	return a + b
}

func FigGreet(name, surname string) {
	fmt.Printf("%s\t%s\n", name, surname)
}

func PersonGreet(name string) {
	fmt.Printf("Hello, %s!\n", name)
}

func Greet() {
	fmt.Println("Hello guys")
}
