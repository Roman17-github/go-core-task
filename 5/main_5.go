package main

import "fmt"

func main() {
	a := []int{65, 3, 58, 678, 64}
	b := []int{64, 2, 3, 43}

	hasIntersection, result := interSection(a, b)

	fmt.Println("Первый слайс:", a)
	fmt.Println("Второй слайс:", b)
	fmt.Println("Есть пересечения:", hasIntersection)
	fmt.Println("Пересекающиеся значения:", result)
}

func interSection(slice1 []int, slice2 []int) (bool, []int) {
	bMap := make(map[int]bool)

	for _, value := range slice2 {
		bMap[value] = true
	}

	result := []int{}

	//мапа чтобы не добавлять одинаковые числа повторно
	used := make(map[int]bool)

	for _, value := range slice1 {
		if bMap[value] && !used[value] {
			result = append(result, value)
			used[value] = true
		}
	}

	return len(result) > 0, result
}
