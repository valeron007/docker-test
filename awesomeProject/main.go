package main

import (
	"fmt"
	"sort"
)

func main() {
	/*
		var buffer [20]byte
		var grid1 [3][3]int
		grid1[1][0], grid1[1][1], grid1[1][2] = 8, 6, 2
		grid2 := [3][3]int{{4, 3}, {8, 6, 2}}
		cities := [...]string{"Shnahai", "Mumbai", "Instanbul", "Beijing"}
		cities[len(cities)-1] = "Karachi"
		fmt.Println("Type      Len    Content")
		fmt.Printf("%-8T %-6d %v\n", buffer, len(buffer), buffer)
		fmt.Printf("%-8T %-6d %v\n", cities, len(cities), cities)
		fmt.Printf("%-8T %-6d %v\n", grid1, len(grid1), grid1)
		fmt.Printf("%-8T %-6d %v\n", grid1, len(grid2), grid2)

		s := []string{"A", "B", "C", "D", "E", "F", "G"}
		t := s[:5]
		u := s[3 : len(s)-1]
		fmt.Println(s, t, u)
		u[1] = "x"
		fmt.Println(s, t, u)
	*/
	buffer := make([]byte, 20, 60)
	grid1 := make([][]int, 3)
	for i := range grid1 {
		grid1[i] = make([]int, 3)
	}

	grid1[1][0], grid1[1][1], grid1[1][2] = 8, 6, 2
	grid2 := [3][3]int{{4, 3}, {8, 6, 2}}
	cities := [...]string{"Shnahai", "Mumbai", "Instanbul", "Beijing"}
	cities[len(cities)-1] = "Karachi"
	fmt.Println("Type      Len  Cap  Content")
	fmt.Printf("%-8T %-6d %-6d %v\n", buffer, len(buffer), cap(buffer), buffer)
	fmt.Printf("%-8T %-6d %-6d %v\n", cities, len(cities), cap(cities), cities)
	fmt.Printf("%-8T %-6d %-6d %v\n", grid1, len(grid1), cap(grid1), grid1)
	fmt.Printf("%-8T %-6d %-6d %v\n", grid1, len(grid2), cap(grid2), grid2)

	amounts := []float64{237, 45, 261.32, 45, 01, 279.99, 303.17}
	sum := 0.0
	for _, amount := range amounts {
		sum += amount
	}

	//fmt.Printf("sum %.1f -> %.1f\n", amounts, sum)
	//s := []string{"A", "B", "C", "D", "E", "F", "G"}
	//t := []string{"K", "L", "M", "N"}
	//u := []string{"m", "n", "o", "p", "q"}
	//
	//s = append(s, "h", "i", "j")
	//s = append(s, t...)
	//s = append(s, u...)
	//b := []byte{'U', 'V'}
	//letters := "wxy"
	//b = append(b, letters...)
	//fmt.Println("%v\n%s\n", s, b)

	//m := []string{"M", "N", "P", "Q", "R"}
	//x := InsertStringSliceCopy(m, []string{"a", "b", "c"}, 0)
	//y := InsertStringSliceCopy(m, []string{"x", "y"}, 3)
	//z := InsertStringSliceCopy(m, []string{"z"}, len(m))
	//fmt.Printf("x:%v\ny:%v\nz:%v\n", x, y, z)

	test := []string{"A", "B", "C", "D", "E", "F", "G"}
	a := RemoveStringSliceCopy(test, 0, 2)
	f := RemoveStringSliceCopy(test, 1, 5)
	c := RemoveStringSliceCopy(test, 4, len(test))
	fmt.Printf("%v\n%v\n%v\n%v\n", test, a, f, c)

	files := []string{"Test.conf", "util.go", "Makefile", "misc.go", "main.go"}
	fmt.Printf("Unsorted: %q\n", files)
	sort.Strings(files)
	fmt.Printf("Underlying bytes: %q\n", files)

	//	отображения
	massForPlanet := make(map[string]float64)
	massForPlanet["Mercury"] = 0.06
	massForPlanet["Venus"] = 0.82
	massForPlanet["Earth"] = 1.00
	massForPlanet["Mars"] = 0.11
	fmt.Println(massForPlanet)
	triangle := make(map[*Point]string, 3)
	triangle[&Point{89, 42, 27}] = "a"
	triangle[&Point{85, 652, 27}] = "b"
	triangle[&Point{7, 44, 45}] = "c"
	fmt.Println(triangle)

}

type Point struct {
	x int
	y int
	z int
}

func (point Point) String() string {
	return fmt.Sprintf("(%d,%d,%d)", point.x, point.y, point.z)
}

func RemoveStringSliceCopy(slice []string, start int, end int) []string {
	result := make([]string, len(slice)-(end-start))
	at := copy(result, slice[:start])
	copy(result[at:], slice[end:])
	return result
}

func InsertStringSliceCopy(slice, insertion []string, index int) []string {
	result := make([]string, len(slice)+len(insertion))
	at := copy(result, slice[:index])
	at += copy(result[at:], insertion)
	copy(result[at:], slice[index:])
	return result
}
