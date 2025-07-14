package main

import (
	"fmt"
	"runtime"
)

func main() {
	//runtime.GOMAXPROCS(1)
	fmt.Println(runtime.NumCPU())
	//go showNumber(100)
	//runtime.Gosched()
	//time.Sleep(time.Second)
	//defer fmt.Println(1)
	//defer fmt.Println(2)
	fmt.Println(sum(2, 3))
	deferValues()

	MakePanic()
	fmt.Println("exit")
}

func MakePanic() {
	defer func() {
		panicValue := recover()
		fmt.Println(panicValue)
	}()
	panic("some panic")
}

func deferValues() {
	for i := 0; i < 10; i++ {
		defer fmt.Println("first", i)
	}

	for i := 0; i < 10; i++ {
		defer fmt.Println("second", i)
	}

}

func sum(x, y int) (sum int) {
	defer func() {
		sum *= 2
	}()
	sum = x + y
	return
}

func showNumber(num int) {
	for i := 0; i < num; i++ {
		fmt.Println(i)
	}
}
