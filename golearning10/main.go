package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	//withoutWait()
	//withWait()
	//writeWithoutConcurrent()
	//writeWithoutMutex()
	//writeWithMutex()
	readWithMutex()
}

func readWithMutex() {
	start := time.Now()
	var (
		counter int
		wg      sync.WaitGroup
		mutex   sync.Mutex
	)

	wg.Add(100)
	for i := 0; i < 50; i++ {
		go func() {
			defer wg.Done()
			mutex.Lock()
			time.Sleep(time.Second)
			_ = counter
			mutex.Unlock()
		}()

		go func() {
			defer wg.Done()
			mutex.Lock()
			time.Sleep(time.Second)
			counter++
			mutex.Unlock()
		}()
	}

	wg.Wait()
	fmt.Println(counter)
	fmt.Println(time.Now().Sub(start).Seconds())
}

func writeWithMutex() {
	start := time.Now()
	var counter int
	var wg sync.WaitGroup
	var mu sync.Mutex

	wg.Add(1000)

	for i := 0; i < 1000; i++ {
		go func() {
			defer wg.Done()
			time.Sleep(time.Nanosecond)
			mu.Lock()
			counter++
			mu.Unlock()
		}()
	}

	wg.Wait()
	fmt.Println(counter)
	fmt.Println(time.Now().Sub(start).Seconds())
}

func writeWithoutMutex() {
	start := time.Now()
	var counter int
	var wg sync.WaitGroup

	wg.Add(1000)

	for i := 0; i < 1000; i++ {
		go func() {
			defer wg.Done()
			time.Sleep(time.Nanosecond)
			counter++
		}()
	}

	wg.Wait()
	fmt.Println(counter)
	fmt.Println(time.Now().Sub(start).Seconds())
}

func writeWithoutConcurrent() {
	start := time.Now()
	var counter int

	for i := 0; i < 1000; i++ {
		time.Sleep(time.Nanosecond)
		counter++
	}

	fmt.Println(counter)
	fmt.Println(time.Now().Sub(start).Seconds())
}

func withoutWait() {
	for i := 0; i < 10; i++ {
		go fmt.Println(i + 1)
	}
	fmt.Println("exit")
}

func withWait() {
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)

		go func(i int) {
			fmt.Println(i + 1)
			wg.Done()
		}(i)
	}
	wg.Wait()
	fmt.Println("exit")
}
