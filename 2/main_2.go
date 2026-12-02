package main

import (
	"fmt"
	"math/rand"
)

func main() {
	originalSlice := generateSlice()

	fmt.Println("Исходный слайс:")
	fmt.Println(originalSlice)

	evenNumbers := sliceExample(originalSlice)

	fmt.Println("\nЧётные числа:")
	fmt.Println(evenNumbers)

	addedSlice := addElements(originalSlice, 100)

	fmt.Println("\nСлайс после добавления числа:")
	fmt.Println(addedSlice)

	copiedSlice := copySlice(originalSlice)

	fmt.Println("\nКопия исходного слайса:")
	fmt.Println(copiedSlice)

	if len(copiedSlice) > 0 {
		copiedSlice[0] = 999
	}

	fmt.Println("\nИсходный слайс после изменения копии:")
	fmt.Println(originalSlice)

	fmt.Println("Изменённая копия:")
	fmt.Println(copiedSlice)

	removedSlice := removeElement(originalSlice, 2)

	fmt.Println("\nСлайс после удаления элемента с индексом 2:")
	fmt.Println(removedSlice)
}

func generateSlice() []int {
	originalSlice := make([]int, 10)

	for i := 0; i < len(originalSlice); i++ {
		originalSlice[i] = rand.Intn(100)
	}

	return originalSlice
}

func sliceExample(originalSlice []int) []int {
	evenNumbers := make([]int, 0)

	for _, number := range originalSlice {
		if number%2 == 0 {
			evenNumbers = append(evenNumbers, number)
		}
	}

	return evenNumbers
}

func addElements(originalSlice []int, number int) []int {
	result := make([]int, 0, len(originalSlice)+1)

	result = append(result, originalSlice...)
	result = append(result, number)

	return result
}

func copySlice(originalSlice []int) []int {
	copiedSlice := make([]int, len(originalSlice))

	copy(copiedSlice, originalSlice)

	return copiedSlice
}
func removeElement(originalSlice []int, index int) []int {
	if index < 0 || index >= len(originalSlice) {
		copySlice(originalSlice)
	}

	result := make([]int, 0, len(originalSlice)-1)

	result = append(result, originalSlice[:index]...)
	result = append(result, originalSlice[index+1:]...)

	return result
}
