package main

import (
	"fmt"
	"golearning14/test"
	"strconv"
	"strings"
	"unicode"
)

func findElement(codes []string, code string) bool {
	for _, cd := range codes {
		if cd == code {
			return true
		}
	}
	return false
}

func rleEncoded(code string) string {
	rleResult := ""
	count := 1

	for i := 1; i < len(code); i++ {
		if code[i] == code[i-1] {
			count++
		} else {
			rleResult += strconv.Itoa(count) + string(code[i-1])
			count = 1
		}
	}
	rleResult += strconv.Itoa(count) + string(code[len(code)-1])

	return rleResult
}

func rleDecode(code string) string {
	result := ""
	countStr := ""
	for i := 0; i < len(code); i++ {
		if unicode.IsDigit(rune(code[i])) {
			countStr += string(rune(code[i]))
		} else {
			count, _ := strconv.Atoi(countStr)
			result += strings.Repeat(string(rune(code[i])), count)
			countStr = ""
		}
	}

	return result
}

type Job [10]string

func jobTest() {
	jobs := []string{"valeron", "php", "c#", "go", "js"}
	jobWork := make(chan string)
	done := make(chan bool, len(jobs))

	go func() {
		for _, job := range jobs {
			jobWork <- job
		}
		close(jobWork)
	}()

	go func() {
		for _, job := range jobs {
			fmt.Println(job)
			done <- true
		}
	}()

	for i := 0; i < len(jobs); i++ {
		<-done
	}
}

func main() {
	fmt.Println(test.DaysInWeekCount)
	fmt.Println(test.Sum(2, 3))
	/*fmt.Println(rleEncoded("aaaaaaaaaaaawwwcccfffdddddddddddddddddddddd"))
	fmt.Println(rleDecode("12a3w3c3f22d"))*/
	//jobTest()
	//showSum()
	//ex := Numbers[int64]{12, 243, 4}
	//fmt.Printf("%v\n", ex)
	//fmt.Println(strconv.Atoi("10"))
	//for _, v := range map[int]int{0: 0, 1: 1, 2: 2, 3: 3, 4: 4, 5: 5} {
	//	fmt.Println(v)
	//}

}

// generic
func showSum() {
	t := []int64{12, 4, 5, 3, 8}
	f := []float64{12.3, 4.5, 5, 3, 8}
	result := sum(t)
	res := sum([]float64{12.34, 4.5, 5.3, 3.7, 8})
	fmt.Println(result)
	fmt.Println(res)
	fmt.Println("contains:", contains(t, 12))
	fmt.Println("contains:", contains(f, 12.3))
}

type Number interface {
	int64 | float64
}

type Numbers[T Number] []T

func sum[V int64 | float64](numbers []V) V {
	var sum V
	for _, number := range numbers {
		sum += number
	}

	return sum
}

func contains[T comparable](elements []T, seachEl T) bool {
	for _, element := range elements {
		if seachEl == element {
			return true
		}
	}
	return false
}
