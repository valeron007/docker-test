package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type Item struct {
	id       string
	price    float64
	quantity int
}

func (item *Item) Cost() float64 {
	return item.price * float64(item.quantity)
}

type SpecialItem struct {
	Item
	cataloId int
}

type LuxuryItem struct {
	Item
	markup float64
}

func (item *LuxuryItem) Cost() float64 {
	return item.markup * item.Item.Cost()
}

type Echanger interface {
	Exchange()
}

type StringPair struct {
	first, second string
}

func (pair StringPair) String() string {
	return fmt.Sprintf("%q %q", pair.first, pair.second)
}

func (pair *StringPair) Exchange() {
	pair.first, pair.second = pair.second, pair.first
}

type Point [2]int

func (point *Point) Exchange() {
	point[0], point[1] = point[1], point[0]
}

type Count int

func (count *Count) Increment()  { *count++ }
func (count *Count) Decrement()  { *count-- }
func (count Count) IsZero() bool { return count == 0 }

type Place struct {
	latitude, longitude float64
	Name                string
}

func New(latitude, longitude float64, name string) *Place {
	return &Place{latitude: latitude, longitude: longitude, Name: name}
}

type Tasks struct {
	slice []string
	Count
}

func (tasks *Tasks) Add(task string) {
	tasks.slice = append(tasks.slice, task)
	tasks.Increment()
}

func (tasks *Tasks) Tally() int {
	return int(tasks.Count)
}

type Optioner interface {
	Name() string
	IsValid() bool
}

type OptionCommon struct {
	ShortName string "short option name"
	LongName  string "long option name"
}

type IntOption struct {
	OptionCommon
	Value, Max, Min int
}

func (option IntOption) Name() string {
	return name(option.ShortName, option.LongName)
}

func (option IntOption) IsValid() bool {
	return option.Min <= option.Value && option.Value <= option.Max
}

func name(shortName, longName string) string {
	if longName == "" {
		return shortName
	}
	return longName
}

func testStructure() {
	/*points := [][2]int{{2, 5}, {-1, 10}, {4, -6}, {9, 12}, {-7, 11}, {12, 14}, {15, -3}}
	for _, point := range points {
		fmt.Printf("%v,%v\n", point[0], point[1])
	}*/

	/*points := []struct{ x, y int }{{2, 5}, {-1, 10}, {4, -6}, {9, 12}, {-7, 11}, {12, 14}, {15, -3}}
	for _, point := range points {
		fmt.Printf("%v,%v\n", point.x, point.y)
	}*/

	/*tasks := Tasks{}
	fmt.Println(tasks.IsZero(), tasks.Tally(), tasks)
	tasks.Add("one")
	tasks.Add("two")
	fmt.Println(tasks.IsZero(), tasks.Tally(), tasks)*/

	rle := "aaabbccccddd"
	result := make(map[string]int)
	for _, sym := range rle {
		v, found := result[string(sym)]
		if !found {
			result[string(sym)] = 1
			continue
		}
		result[string(sym)] = v + 1
	}
	fmt.Printf("%#v\n", result)

	rleResult := ""
	for k, v := range result {
		rleResult += k + string(v)
	}
	fmt.Println(rleResult)
}

func main() {
	testStructure()

	/*
		var count Count
		i := int(count)
		count.Increment()
		j := int(count)
		count.Decrement()
		k := int(count)
		fmt.Println(count, i, j, k, count.IsZero())
		fmt.Println("*************")
		point := Point{1, 4}
		fmt.Println(point)
		point.Exchange()
		fmt.Println(point)
		pairTest := StringPair{"valeron", "andryuschenko"}
		fmt.Println(pairTest.String())
		pairTest.Exchange()
		fmt.Println(pairTest.String())
		special := SpecialItem{Item{"Green", 3, 5}, 207}
		fmt.Println(special.id, special.price, special.quantity, special.cataloId)
		fmt.Println(special.Cost())
		luxury := LuxuryItem{Item{"Blue", 4, 5}, 200}
		fmt.Printf("Luxury: %T:%v\n", luxury, luxury)
		fmt.Println(luxury.Cost())
	*/
	//chanAsPromise()
	//chanAsMutex()
	//addMutex()
	//addAtomic()
}

func addAtomic() {
	start := time.Now()
	var (
		counter int64
		wg      sync.WaitGroup
	)

	wg.Add(1000)
	for i := 0; i < 1000; i++ {
		go func() {
			defer wg.Done()
			atomic.AddInt64(&counter, 1)
		}()
	}
	wg.Wait()
	fmt.Println(counter)
	fmt.Println("With atomic:", time.Now().Sub(start).Seconds())
}

func addMutex() {
	start := time.Now()
	var (
		count int
		wg    sync.WaitGroup
		mx    sync.Mutex
	)

	wg.Add(1000)

	for i := 0; i < 1000; i++ {
		go func() {
			defer wg.Done()
			mx.Lock()
			count++
			mx.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println(count)
	fmt.Println("With mutex:", time.Now().Sub(start).Seconds())
}

func makeRequest(num int) <-chan string {
	responseChan := make(chan string)

	go func() {
		time.Sleep(time.Second)
		responseChan <- fmt.Sprintf("response number %d", num)
	}()
	return responseChan
}

func chanAsMutex() {
	var counter int
	mutexChan := make(chan struct{}, 1)
	wg := sync.WaitGroup{}

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mutexChan <- struct{}{}
			counter++
			<-mutexChan
		}()
	}

	wg.Wait()
	fmt.Println("Counter:", counter)
}

func chanAsPromise() {
	firstResponseChan := makeRequest(3)
	secondResponseChan := makeRequest(10)

	fmt.Println(<-firstResponseChan, <-secondResponseChan)
}
