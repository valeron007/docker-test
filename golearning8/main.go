package main

import "fmt"

func main() {
	var defaultMap map[int64]string

	fmt.Printf("Type:%T\t Value: %v\n", defaultMap, defaultMap)
	fmt.Printf("Len: %d\n", len(defaultMap))

	mapByMake := make(map[string]string)
	fmt.Printf("Type:%T\t Value: %v\n", mapByMake, mapByMake)
	fmt.Printf("Len: %d\n", len(mapByMake))

	mapByMakeCap := make(map[string]string, 3)
	fmt.Printf("Type:%T\t Value: %v\n", mapByMakeCap, mapByMakeCap)
	fmt.Printf("Len: %d\n", len(mapByMakeCap))

	mapByLiteral := map[string]int{"Vasya": 18, "Petya": 12}
	fmt.Printf("Type:%T\t Value: %v\n", mapByLiteral, mapByLiteral)
	fmt.Printf("Len: %d\n", len(mapByLiteral))

	mapWithNew := *new(map[string]string)
	fmt.Printf("Type:%T\t Value: %v\n", mapWithNew, mapWithNew)
	fmt.Printf("Len: %d\n", len(mapWithNew))

}
