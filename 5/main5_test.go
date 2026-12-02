package main

import (
	"reflect"
	"testing"
)

func TestIntersection(t *testing.T) {
	a := []int{65, 3, 58, 678, 64}
	b := []int{64, 2, 3, 43}

	expected := []int{3, 64}

	hasIntersection, result := interSection(a, b)

	if !hasIntersection {
		t.Error("Ожидалось наличие пересечений")
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestIntersectionNoMatches(t *testing.T) {
	a := []int{1, 2, 3}
	b := []int{4, 5, 6}

	expected := []int{}

	hasIntersection, result := interSection(a, b)

	if hasIntersection {
		t.Error("Не должно быть пересечений")
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestIntersectionEmptyFirstSlice(t *testing.T) {
	a := []int{}
	b := []int{1, 2, 3}

	expected := []int{}

	hasIntersection, result := interSection(a, b)

	if hasIntersection {
		t.Error("Не должно быть пересечений")
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestIntersectionEmptySecondSlice(t *testing.T) {
	a := []int{1, 2, 3}
	b := []int{}

	expected := []int{}

	hasIntersection, result := interSection(a, b)

	if hasIntersection {
		t.Error("Не должно быть пересечений")
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestIntersectionBothEmpty(t *testing.T) {
	a := []int{}
	b := []int{}

	expected := []int{}

	hasIntersection, result := interSection(a, b)

	if hasIntersection {
		t.Error("Не должно быть пересечений")
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestIntersectionIdenticalSlices(t *testing.T) {
	a := []int{1, 2, 3}
	b := []int{1, 2, 3}

	expected := []int{1, 2, 3}

	hasIntersection, result := interSection(a, b)

	if !hasIntersection {
		t.Error("Ожидалось наличие пересечений")
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestIntersectionDuplicates(t *testing.T) {
	a := []int{1, 2, 2, 3, 3}
	b := []int{2, 3, 3, 4}

	expected := []int{2, 3}

	hasIntersection, result := interSection(a, b)

	if !hasIntersection {
		t.Error("Ожидалось наличие пересечений")
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestIntersectionNegativeNumbers(t *testing.T) {
	a := []int{-5, 0, 10, -20}
	b := []int{0, -20, 30}

	expected := []int{0, -20}

	hasIntersection, result := interSection(a, b)

	if !hasIntersection {
		t.Error("Ожидалось наличие пересечений")
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}
