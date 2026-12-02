package main

import "fmt"

func main() {
	input := make(chan uint8)

	output := pipeline(input)

	go func() {
		numbers := []uint8{2, 3, 4, 5}

		for _, number := range numbers {
			input <- number
		}

		close(input)
	}()

	for result := range output {
		fmt.Println(result)
	}
}

func pipeline(input <-chan uint8) <-chan float64 {
	result := make(chan float64)

	go func() {
		defer close(result)

		for number := range input {
			value := float64(number)
			cube := value * value * value
			result <- cube
		}
	}()

	return result
}
