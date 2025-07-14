package main

import "fmt"

type Builder interface {
	Build()
}

type Person struct {
	Name string
	Age  int
}

type WorkExperience struct {
	Name string
	Age  int
}

func (p Person) printName() {
	fmt.Println(p.Name)
}

func (p WoodBuilder) printName() {
	fmt.Println(p.Name)
}

type WoodBuilder struct {
	Person
	Name string
	//WorkExperience
}

func (wb WoodBuilder) Build() {
	fmt.Println("Building house is wood!")
}

func (br BrickBuilder) Build() {
	fmt.Println("Building house is brick!")
}

type BrickBuilder struct {
	Person
}

type Building struct {
	Builder
	Name string
}

func useCase() {
	woodenBuilding := Building{
		Builder: WoodBuilder{
			Person: Person{
				Name: "Vlad",
				Age:  34,
			}},
		Name: "Wood House",
	}
	woodenBuilding.Build()
	brickBuilding := Building{
		Builder: BrickBuilder{
			Person: Person{
				Name: "Brick",
				Age:  32,
			}},
		Name: "Brick House",
	}
	brickBuilding.Build()
}

func main() {
	//builder := WoodBuilder{Person{Name: "John", Age: 25}, "Bob"}
	useCase()
}
