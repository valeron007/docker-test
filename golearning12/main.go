package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
)

func main() {
	//baseKnowledge()
	workerPool()
}

func workerPool() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	wg := &sync.WaitGroup{}
	numberToProccess, processNumbers := make(chan int, 5), make(chan int, 5)

	for i := 0; i <= runtime.NumCPU(); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			worker(ctx, numberToProccess, processNumbers)
		}()

	}

	go func() {
		for i := 0; i < 1000; i++ {
			numberToProccess <- i
		}
		close(numberToProccess)
	}()

	go func() {
		wg.Wait()
		close(processNumbers)
	}()

	var counter int
	for resultValue := range processNumbers {
		counter++
		fmt.Println(resultValue)
	}
	fmt.Println(counter)
}

func worker(ctx context.Context, toProcess <-chan int, processed chan<- int) {
	for {
		select {
		case <-ctx.Done():
			return
		case value, ok := <-toProcess:
			if ok {
				return
			}
			time.Sleep(time.Millisecond)
			processed <- value * value
		}
	}
}

func baseKnowledge() {
	ctx := context.Background()
	fmt.Println(ctx)

	toDo := context.TODO()
	fmt.Println(toDo)

	withValue := context.WithValue(ctx, "name", "valeron")
	fmt.Println(withValue.Value("name"))

	withCancel, cancel := context.WithCancel(withValue)
	fmt.Println("err1:", withCancel.Err())
	cancel()
	fmt.Println("err2", withCancel.Err())

	withDeadline, cancel := context.WithDeadline(ctx, time.Now().Add(time.Second*3))
	defer cancel()
	fmt.Println(withDeadline.Deadline())
	fmt.Println("err3", withDeadline.Err())
	fmt.Println(<-withDeadline.Done())

	withTimeOut, cancel := context.WithTimeout(ctx, time.Second*2)
	defer cancel()
	fmt.Println(<-withTimeOut.Done())
}
