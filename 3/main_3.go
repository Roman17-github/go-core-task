package main

import "fmt"

type StringIntMap struct {
	data map[string]int
}

func main() {
	users := StringIntMap{}

	users.Add("Иван", 25)
	users.Add("Роман", 30)
	users.Add("Сергей", 22)

	fmt.Println("Исходная мапа:")
	fmt.Println(users.data)

	value, ok := users.Get("Иван")

	if ok {
		fmt.Println("\nЗначение Иван", value)
	} else {
		fmt.Println("\nИван не найден")
	}

	fmt.Println("\nСуществует ли Иван:", users.Exists("Иван"))
	fmt.Println("Существует ли Сергей:", users.Exists("Сергей"))

	copied := users.Copy()

	fmt.Println("\nКопия мапы:")
	fmt.Println(copied)

	copied["Иван"] = 100

	fmt.Println("\nОригинальная мапа после изменения копии:")
	fmt.Println(users.data)

	fmt.Println("Изменённая копия:")
	fmt.Println(copied)

	users.Remove("Сергей")

	fmt.Println("\nКарта после удаления Сергей:")
	fmt.Println(users.data)
}

func (m *StringIntMap) Add(key string, value int) {
	if m.data == nil {
		m.data = make(map[string]int)
	}

	m.data[key] = value
}

func (m *StringIntMap) Remove(key string) {
	delete(m.data, key)
}

func (m *StringIntMap) Copy() map[string]int {
	copiedMap := make(map[string]int)

	for key, value := range m.data {
		copiedMap[key] = value
	}

	return copiedMap
}

func (m *StringIntMap) Exists(key string) bool {
	_, exists := m.data[key]
	return exists
}

func (m *StringIntMap) Get(key string) (int, bool) {
	value, exists := m.data[key]
	return value, exists
}
