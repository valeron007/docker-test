package main

import "fmt"

type Runner interface {
	Run() string
}

type Swimmer interface {
	Swim() string
}

type Flyer interface {
	Fly() string
}

type Ducker interface {
	Runner
	Swimmer
	Flyer
}

type Human struct {
	Name string
}

func (h Human) Run() string {
	return fmt.Sprintf("Human %s run!", h.Name)
}

func (h Human) writeCode() {
	fmt.Println("Human write code")
}

type Duck struct {
	Name, Surname string
}

func (d Duck) Run() string {
	return fmt.Sprintf("Duck %s run!", d.Name)
}

func (d Duck) Swim() string {
	return fmt.Sprintf("Duck %s swimming!", d.Name)
}

func (d Duck) Fly() string {
	return fmt.Sprintf("Duck %s flying!", d.Name)
}

func main() {
	var runner Runner
	fmt.Printf("Type:%T\t Value:%v\n", runner, runner)

	var unnamedRun *Human
	fmt.Printf("Type:%T\t Value:%v\n", unnamedRun, unnamedRun)

	runner = unnamedRun
	fmt.Printf("Type:%T\t Value:%v\n", runner, runner)

	namedRunner := &Human{Name: "John"}
	fmt.Printf("Type:%T\t Value:%v\n", namedRunner, namedRunner)
	polymorfism(namedRunner)
	TypeAsseriont(namedRunner)
	runner = namedRunner
	fmt.Printf("Type:%T\t Value:%v\n", runner, runner)
	fmt.Printf(runner.Run())
	donald := &Duck{Name: "Donald", Surname: "Duck"}
	runner = donald
	fmt.Printf("Type:%T\t Value:%v\n", runner, runner)
	fmt.Printf(runner.Run())
	polymorfism(runner)
	TypeAsseriont(runner)

}

func polymorfism(runner Runner) {
	fmt.Println("Polymorfism")
	fmt.Println(runner.Run())
	fmt.Println("Polymorfism end")
}

func TypeAsseriont(runner Runner) {
	fmt.Printf("Type:%T\t Value:%v\n", runner, runner)

	if human, ok := runner.(*Human); ok {
		fmt.Printf("Type:%T\t Value:%v\n", human, human)
		human.writeCode()
	}

	if duck, ok := runner.(*Duck); ok {
		fmt.Printf("Type:%T\t Value:%v\n", duck, duck)
		fmt.Println(duck.Fly())
	}

	switch v := runner.(type) {
	case *Human:
		fmt.Println(v.Run())
	case *Duck:
		fmt.Println(v.Swim())
	default:
		fmt.Printf("%T\t Value:%v\n", v, v)
	}
}
