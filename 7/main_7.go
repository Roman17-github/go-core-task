package main

import "sync"

func main() {
	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int)

	go func() {
		defer close(ch1)

		ch1 <- 1
		ch1 <- 2
		ch1 <- 3
	}()

	go func() {
		defer close(ch2)

		ch2 <- 4
		ch2 <- 5
		ch2 <- 6
	}()

	go func() {
		defer close(ch3)

		ch3 <- 7
		ch3 <- 8
		ch3 <- 9
	}()

	result := merge(ch1, ch2, ch3)

	for value := range result {
		println(value)
	}
}

func merge(channels ...<-chan int) <-chan int {
	result := make(chan int)

	var wg sync.WaitGroup

	for _, ch := range channels {
		wg.Add(1)

		go func(ch <-chan int) {
			defer wg.Done()

			for value := range ch {
				result <- value
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(result)
	}()

	return result
}
