package main

import (
	"fmt"
	"math/rand"
)

func main() {
	ch := generateRandomNumbers(10)

	for number := range ch {
		fmt.Println(number)
	}
}

func generateRandomNumbers(count int) <-chan int {
	ch := make(chan int)

	go func() {
		defer close(ch)

		for i := 0; i < count; i++ {
			number := rand.Intn(100)
			ch <- number
		}
	}()

	return ch
}
