package main

import (
	"fmt"
	"unsafe"
)

func main() {
	var intArr [3]int
	fmt.Printf("intArr: %v\n", intArr)
	intArr[0] = 10
	intArr[1] = 2
	intArr[2] = 3
	fmt.Printf("intArr: %v\n", intArr)
	intArr2 := [3]int{1, 2, 3}
	fmt.Printf("intArr2: %v\n", intArr2)
	stringArr := [...]string{"a", "b", "c", "d"}
	fmt.Printf("stringArr: %v\n", stringArr)

	for i := 0; i < len(stringArr); i++ {
		fmt.Printf("stringArr[%d]: %v\n", i, stringArr[i])
	}

	for inx, val := range intArr {
		fmt.Printf("intArr[%d]: %v\n", inx, val)
	}

	var sl []int
	fmt.Printf("sl: %v\n", sl)
	fmt.Printf("len: %v\t Capacity: %d\n", len(sl), cap(sl))
	showAllElements(1, 2, 3)
	showAllElements(1, 2, 3, 4, 5, 6, 7, 8, 9)

	firstSlice := []int{10, 20, 12, 3}
	secondSlice := []int{10, 20, 30, 40}
	showAllElements(firstSlice...)
	showAllElements(secondSlice...)
	newSlice := append(firstSlice, secondSlice...)
	fmt.Println("******************")
	showAllElements(newSlice...)
	convertArrayToPointer()
	passToFunction()
	fmt.Printf("**********************\n")
	sliceWithNew()
	fmt.Printf("++++++++++++++++++++++++\n")
	getSlice()
	fmt.Printf("-----------------------\n")
	copySlice()
	fmt.Printf("33333333333333333333333333333333\n")
	deleteElement()
}

func deleteElement() {
	slice := []int{1, 2, 3, 4, 5}
	i := 2
	fmt.Printf("Type: %T Value: %#v\n", slice, slice)
	fmt.Printf("Length: %d Capacity: %d\n", len(slice), cap(slice))

	slice = append(slice[:i], slice[i+1:]...)
	fmt.Printf("Type: %T Value: %#v\n", slice, slice)
	fmt.Printf("Length: %d Capacity: %d\n", len(slice), cap(slice))
	fmt.Println(slice)

	//slice = []int{1, 2, 3, 4, 5}

	//withCopy := slice[:i]

}

func copySlice() {
	destination := make([]string, 0, 2)
	source := []string{"Vasya", "Petya", "Katya"}

	fmt.Println("Copied:", copy(destination, source))
	fmt.Printf("Type: %T Value: %v\n", destination, destination)
	fmt.Printf("Length: %d Capacity: %d\n", len(destination), cap(destination))

	destination = make([]string, 2, 3)
	fmt.Println("Copied:", copy(destination, source))
	fmt.Printf("Type: %T Value: %v\n", destination, destination)
	fmt.Printf("Length: %d Capacity: %d\n", len(destination), cap(destination))

	destination = make([]string, len(source))
	fmt.Println("Copied:", copy(destination, source))
	fmt.Printf("Type: %T Value: %v\n", destination, destination)
	fmt.Printf("Length: %d Capacity: %d\n", len(destination), cap(destination))

	var defaultString []string
	fmt.Printf("Type: %T Value: %v\n", defaultString, defaultString)
	fmt.Printf("Length: %d Capacity: %d\n", len(defaultString), cap(defaultString))

	fmt.Println("Copied:", copy(defaultString, source))
	fmt.Printf("Type: %T Value: %v\n", defaultString, defaultString)
	fmt.Printf("Length: %d Capacity: %d\n", len(defaultString), cap(defaultString))

	rightCopy := append(make([]string, 0, len(source)), source...)
	fmt.Printf("Type: %T Value: %v\n", rightCopy, rightCopy)
	fmt.Printf("Length: %d Capacity: %d\n", len(rightCopy), cap(rightCopy))
}

func getSlice() {
	intArr := [...]int{1, 2, 3, 4, 5}
	fmt.Printf("Type: %T\t intArr: %v\n", intArr, intArr)
	intSlice := intArr[1:3]
	fmt.Printf("Type: %T\t intSlice: %v\n", intSlice, intSlice)
	fmt.Printf("Length: %v\t Capacity: %d\n", len(intSlice), cap(intSlice))

	fullSlice := intArr[:]
	fmt.Printf("Type: %T\t fullSlice: %v\n", fullSlice, fullSlice)
	fmt.Printf("Length: %v\t Capacity: %d\n", len(fullSlice), cap(fullSlice))

	intSlice2 := fullSlice[:3]
	fmt.Printf("Type: %T\t intSlice2: %v\n", intSlice2, intSlice2)
	fmt.Printf("Length: %v\t Capacity: %d\n", len(intSlice2), cap(intSlice2))

	intArr[2] = 500
	fmt.Printf("Type: %T\t intArr: %v\n", intArr, intArr)
	fmt.Printf("Type: %T\t intSlice: %v\n", intSlice, intSlice)
	fmt.Printf("Type: %T\t intSlice: %v\n", intSlice2, intSlice2)
	fmt.Printf("Type: %T\t fullSlice: %v\n", fullSlice, fullSlice)

}

func showAllElements(values ...int) {
	for _, val := range values {
		fmt.Printf("val: %v\n", val)
	}
}

func convertArrayToPointer() {
	initialSlice := []int{1, 2, 3}
	fmt.Printf("Type: %T\t Value: %v\n", initialSlice, initialSlice)
	fmt.Printf("Length: %d\t Capacity: %d\n", len(initialSlice), cap(initialSlice))

	arr := (*[3]int)(unsafe.Pointer(&initialSlice))
	fmt.Printf("Type: %T\t Value: %v\n", arr, arr)
	fmt.Printf("Length: %d\t Capacity: %d\n", len(arr), cap(arr))
}

func passToFunction() {
	initialSlice := []int{1, 2}
	fmt.Printf("Type: %T\t Value: %v\n", initialSlice, initialSlice)
	fmt.Printf("Length: %d\t Capacity: %d\n", len(initialSlice), cap(initialSlice))

	changValue(initialSlice)
	fmt.Printf("Type: %T\t Value: %v\n", initialSlice, initialSlice)
	fmt.Printf("Length: %d\t Capacity: %d\n", len(initialSlice), cap(initialSlice))

	newSlice := append(initialSlice, 3)
	fmt.Printf("Type: %T\t Value: %v\n", newSlice, newSlice)
	fmt.Printf("Length: %d\t Capacity: %d\n", len(newSlice), cap(newSlice))

}

func changValue(slice []int) {
	slice[1] = 15
}

func sliceWithNew() {
	slicePointer := new([]int)
	fmt.Printf("Type: %T\t Value: %v\n", slicePointer, slicePointer)
	fmt.Printf("Length: %d\t Capacity: %d\n", len(*slicePointer), cap(*slicePointer))

	newSlice := append(*slicePointer, 5)
	fmt.Printf("Type: %T\t Value: %v\n", newSlice, newSlice)
	fmt.Printf("Length: %d\t Capacity: %d\n", len(newSlice), cap(newSlice))

}
