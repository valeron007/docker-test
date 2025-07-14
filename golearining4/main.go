package main

import (
	"fmt"
	"time"
)

type OurString string
type OurInt int

type Person struct {
	Name string
	Age  int
}

type Square struct {
	Side int
}

func (s Square) Perimetr() {
	fmt.Printf("%T\t%v", s, s)
	fmt.Printf("Perimetr squares are: %d\n", s.Side*4)
}

func (s *Square) Scale(multiplier int) {
	fmt.Printf("%T, %#v \n", s, s)
	s.Side *= multiplier
}

func (s Square) WrongScale(multiplier int) {
	fmt.Printf("%T, %#v \n", s, s)
	s.Side *= multiplier
	fmt.Printf("%T, %#v \n", s, s)
}

func main() {
	var customString OurString
	fmt.Printf("%T\t %#v\n", customString, customString)
	customString = "Hello"
	fmt.Printf("%T\t %#v\n", customString, customString)

	var customInt OurInt
	fmt.Printf("%T\t %#v\n", customInt, customInt)
	customInt = OurInt(5)
	fmt.Printf("%T\t %#v\n", customInt, customInt)
	customInt = 10
	fmt.Printf("%T\t %#v\n", customInt, customInt)

	var John Person
	fmt.Printf("%T\t %#v\n", John, John)

	John = Person{}
	fmt.Printf("%T\t %#v\n", John, John)
	John.Name = "John"
	John.Age = 33
	fmt.Printf("%T\t %#v\n", John, John)

	Brad := Person{
		Name: "Brad",
		Age:  35,
	}
	fmt.Printf("%T\t %#v\n", Brad, Brad)

	Vladimir := Person{"Vladimir", 23}
	fmt.Printf("%T\t %#v\n", Vladimir, Vladimir)
	pVladimir := &Vladimir
	fmt.Println((*pVladimir).Name)
	fmt.Println(pVladimir.Name)
	pIvan := &Person{"Ivan", 50}
	fmt.Println(*pIvan)

	unnamedStruct := struct {
		Name     string
		LastName string
		BirthDay string
	}{
		Name:     "Valeron",
		LastName: "Valeron",
		BirthDay: fmt.Sprintf("%s", time.Now()),
	}
	fmt.Println(unnamedStruct)

	square := Square{Side: 4}
	pSquare := &square
	square2 := Square{Side: 2}
	square.Perimetr()
	square2.Perimetr()

	pSquare.Scale(2)
	pSquare.Perimetr()
	square.Scale(2)
	square.Perimetr()
	pSquare.Perimetr()
	square.WrongScale(2)
	square.Perimetr()
}
