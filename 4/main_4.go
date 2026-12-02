package main

import "fmt"

func main() {
	slice1 := []string{
		"apple",
		"banana",
		"cherry",
		"country",
		"43",
		"lead",
		"eyes",
	}

	slice2 := []string{
		"banana",
		"country",
		"car",
	}

	result := difference(slice1, slice2)

	fmt.Println("Первый слайс:", slice1)
	fmt.Println("Второй слайс:", slice2)
	fmt.Println("Результат:", result)
}

func difference(slice1 []string, slice2 []string) []string {
	slice2Map := make(map[string]bool)

	for _, value := range slice2 {
		slice2Map[value] = true
	}

	result := []string{}

	for _, value := range slice1 {
		if _, exists := slice2Map[value]; !exists {
			result = append(result, value)
		}
	}

	return result
}
