package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	age := 15
	//basic syntax
	if age < 18 {
		fmt.Println("Вы слишком молоды!")
	}
	//short syntax
	if isChild := isChildren(age); isChild == true {
		fmt.Printf("Вы ребёнок:%d\n", age)
	} else {
		fmt.Printf("Вы взрослый:%d\n", age)
	}
	//for
	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}
	sum := 1
	for sum < 20 {
		sum += 5
		fmt.Println(sum)
	}

	//switch
	rand.Seed(time.Now().UnixNano())
	value := rand.Intn(10)
	fmt.Printf("value:%d\n", value)

	switch value {
	case 1:
		fmt.Println("Number is one")
	case 2, 4:
		fmt.Println("Number is two")
	case 10, 9:
		fmt.Println("Number is 10 || 9")
	default:
		fmt.Println("Number is default")
	}

	switch num := rand.Intn(10); num {
	case 1, 2, 3:
		fmt.Printf("Number is 1,2,3")
	case 5:
		fmt.Printf("Number is 5")
	case 6, 7:
		fmt.Printf("Number is 6,7")
		fallthrough
	default:
		fmt.Printf("Number is default")
	}

}

func isChildren(age int) bool {
	return age > 18
}
