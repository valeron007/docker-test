package main

import "fmt"

func main() {
	var intPointer *int
	fmt.Printf("%T\t%#v\n", intPointer, intPointer)

	//fmt.Printf("%T %#v %#v \n", intPointer, intPointer)
	var a int64 = 7
	fmt.Printf("%T\t%v\n", a, a)

	var pointerA *int64 = &a
	fmt.Printf("%T\t%v\t%#v\n", pointerA, pointerA, *pointerA)

	var newPointer = new(float32)
	fmt.Printf("%T\t%v\t%v\n", newPointer, newPointer, *newPointer)
	*newPointer = 3.45
	fmt.Printf("%T\t%v\t%v\n", newPointer, newPointer, *newPointer)

	num := 3
	square(num)
	fmt.Println(num)

	squarePointer(&num)
	fmt.Println(num)

	var wallet1 *int
	fmt.Println(hasWallet(wallet1))

	wallet2 := 0
	fmt.Println(hasWallet(&wallet2))

	wallet3 := 100
	fmt.Println(hasWallet(&wallet3))
}

func hasWallet(money *int) bool {
	return money != nil
}

func squarePointer(num *int) {
	*num *= *num
}

func square(num int) {
	num *= num
}
