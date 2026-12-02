package main

import (
	"reflect"
	"testing"
)

func TestGenerateSlice(t *testing.T) {
	result := generateSlice()

	if len(result) != 10 {
		t.Errorf("Ожидалась длина 10, получено %d", len(result))
	}

	for _, number := range result {
		if number < 0 || number >= 100 {
			t.Errorf("Число %d находится за пределами диапазона", number)
		}
	}
}

func TestSliceExample(t *testing.T) {
	input := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	expected := []int{2, 4, 6, 8, 10}

	result := sliceExample(input)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}

	if !reflect.DeepEqual(input, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}) {
		t.Error("Исходный слайс не должен изменяться")
	}
}

func TestAddElements(t *testing.T) {
	input := []int{1, 2, 3, 4, 5}

	expected := []int{1, 2, 3, 4, 5, 100}

	result := addElements(input, 100)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}

	if !reflect.DeepEqual(input, []int{1, 2, 3, 4, 5}) {
		t.Error("Исходный слайс не должен изменяться")
	}
}

func TestCopySlice(t *testing.T) {
	original := []int{1, 2, 3, 4, 5}

	copied := copySlice(original)

	if !reflect.DeepEqual(original, copied) {
		t.Error("Копия должна содержать те же элементы")
	}

	copied[0] = 100

	if original[0] == copied[0] {
		t.Error("Изменение копии не должно влиять на оригинал")
	}
}

func TestRemoveElement(t *testing.T) {
	input := []int{10, 20, 30, 40, 50}

	expected := []int{10, 20, 40, 50}

	result := removeElement(input, 2)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}

	if !reflect.DeepEqual(input, []int{10, 20, 30, 40, 50}) {
		t.Error("Исходный слайс не должен изменяться")
	}
}

func TestRemoveFirstElement(t *testing.T) {
	input := []int{10, 20, 30}

	expected := []int{20, 30}

	result := removeElement(input, 0)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestRemoveLastElement(t *testing.T) {
	input := []int{10, 20, 30}

	expected := []int{10, 20}

	result := removeElement(input, 2)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestRemoveInvalidIndex(t *testing.T) {
	input := []int{10, 20, 30}

	result := removeElement(input, 10)

	if !reflect.DeepEqual(result, input) {
		t.Error("При неправильном индексе слайс не должен изменяться")
	}
}
