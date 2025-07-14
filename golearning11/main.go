package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	//unbuffering()
	//bufferingChannel()
	//forRange()
	//counterTest()
	//TestSelect()
	//baseSelect()
	graceFullShutdown()
}

func graceFullShutdown() {
	sigChan := make(chan os.Signal, 1)

	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	timer := time.After(10 * time.Second)

	for {
		select {
		case <-timer:
			fmt.Println("time is up")
			return
		case sig := <-sigChan:
			fmt.Println("Stopped by signal", sig)
			return
		}
	}

}

/*
func testAnswer() {
	const allDone = 2
	doneCount := 0
	answerA := make(chan int)
	answerB := make(chan int)

	defer func() {
		close(answerA)
		close(answerB)
	}()
	done := make(chan bool)
	defer func() {
		close(done)
	}()

	go expensiveComputation(data1, answerA, done)
	go expensiveComputation(data2, answerB, done)

	for doneCount != allDone {
		var which, result int
		select {
		case result = <-answerA:
			which = 'A'
		case result = <-answerB:
			which = 'B'
		}
		if which != 0 {
			fmt.Printf("%c->%d", which, result)
		}
	}
	fmt.Println()
}


func expensiveComputation(data Data, answer chan int, done chan bool) {
	finished := false
	for !finished {
		answer <- result
	}
	done <- true
}

*/

func baseSelect() {
	/*bufferdString := make(chan string, 3)
	bufferdString <- "first"
	select {
	case str := <-bufferdString:
		fmt.Println("read:", str)
	case bufferdString <- "second":
		fmt.Println("write:", <-bufferdString, <-bufferdString)
	}*/

	/*unbufChan := make(chan int)

	go func() {
		time.Sleep(time.Second)
		unbufChan <- 1
	}()

	select {
	case bufferdString <- "third":
		fmt.Println("unblocking writing")
	case val := <-unbufChan:
		fmt.Println("read:", val)
	case <-time.After(time.Millisecond * 1500):
		fmt.Println("time is up")
		default:
			fmt.Println("default case")
	}*/

	resultChan := make(chan int)
	timer := time.After(time.Second)

	go func() {
		defer close(resultChan)

		for i := 0; i < 2000; i++ {
			select {
			case <-timer:
				fmt.Println("time is up")
				return
			default:
				//time.Sleep(time.Nanosecond)
				resultChan <- i
			}
		}

	}()

	for v := range resultChan {
		fmt.Println(v)
	}
}

func forRange() {
	bufferedChannel := make(chan int, 3)
	numbers := []int{3, 6, 4, 9}
	go func() {
		for _, number := range numbers {
			bufferedChannel <- number
		}
		close(bufferedChannel)
	}()

	for {
		v, ok := <-bufferedChannel
		fmt.Println(v, ok)
		if !ok {
			break
		}
	}

	bufferedChannel = make(chan int, 3)
	go func() {
		for _, num := range numbers {
			bufferedChannel <- num
		}
		close(bufferedChannel)
	}()

	for v := range bufferedChannel {
		fmt.Println("buffered=", v)

	}

	unbufferedChannel := make(chan int)
	go func() {
		for _, number := range numbers {
			unbufferedChannel <- number
		}
		close(unbufferedChannel)
	}()

	for v := range unbufferedChannel {
		fmt.Println("unbuffered=", v)
	}
}

func nilChanel() {
	var nilChannel chan int
	fmt.Printf("Len: %d Cap: %d\n", len(nilChannel), cap(nilChannel))

	//nilChannel <- 1 //помещаем запись

	//<-nilChannel

	close(nilChannel)
}

func TestSelect() {
	channels := make([]chan bool, 6)
	for i := range channels {
		channels[i] = make(chan bool)
	}

	go func() {
		for {
			channels[rand.IntN(6)] <- true
		}
	}()

	for i := 0; i < 36; i++ {
		var x int
		select {
		case <-channels[0]:
			x = 1
		case <-channels[1]:
			x = 2
		case <-channels[2]:
			x = 3
		case <-channels[3]:
			x = 4
		case <-channels[4]:
			x = 5
		case <-channels[5]:
			x = 6
		}
		fmt.Printf("%d ", x)
	}
	fmt.Println()

}

func counterTest() {
	counterA := createCounter(2)
	counterB := createCounter(100)

	for i := 0; i < 5; i++ {
		a := <-counterA
		fmt.Printf("(A->%d, B->%d)", a, <-counterB)
	}
	fmt.Println()
}
func createCounter(x int) chan int {
	next := make(chan int)
	go func(i int) {
		for {
			next <- i
			i++
		}
	}(x)
	return next
}

func bufferingChannel() {
	bufferChannel := make(chan int, 2)
	fmt.Printf("Len: %d Cap: %d\n", len(bufferChannel), cap(bufferChannel))

	bufferChannel <- 1
	bufferChannel <- 2
	fmt.Printf("Len: %d Cap: %d\n", len(bufferChannel), cap(bufferChannel))
	bufferChannel <- 3
	fmt.Println(<-bufferChannel)
	fmt.Println(<-bufferChannel)
	fmt.Printf("Len: %d Cap: %d\n", len(bufferChannel), cap(bufferChannel))

}

func unbuffering() {
	var writeChannel = make(chan<- int)
	writeChannel <- 1
	var readChannel = make(<-chan int)
	<-readChannel
	var unbufferingChanel = make(chan int)
	fmt.Printf("Len: %d Cap: %d\n", len(unbufferingChanel), cap(unbufferingChanel))

	//unbufferingChanel <- 1
	//<-unbufferingChanel

	go func(chanForWritting chan<- int) {
		time.Sleep(time.Second)
		unbufferingChanel <- 1
	}(unbufferingChanel)

	value := <-unbufferingChanel
	fmt.Println(value)

	go func(chanForReading <-chan int) {
		time.Sleep(time.Second)
		value := <-chanForReading
		fmt.Println(value)
	}(unbufferingChanel)

	unbufferingChanel <- 2
	/*
		go func() {
			time.Sleep(time.Millisecond * 500)
			close(unbufferingChanel)
		}()

			go func() {
				time.Sleep(time.Second)
				fmt.Println(<-unbufferingChanel)
			}()
	*/

	//unbufferingChanel <- 3
	close(unbufferingChanel)
	//close(unbufferingChanel)
}
