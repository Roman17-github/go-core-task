package main

import (
	"reflect"
	"testing"
)

func TestDifference(t *testing.T) {
	slice1 := []string{"apple", "banana", "cherry", "date"}
	slice2 := []string{"banana", "date"}

	expected := []string{"apple", "cherry"}

	result := difference(slice1, slice2)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestDifferenceEmptySecondSlice(t *testing.T) {
	slice1 := []string{"apple", "banana"}
	slice2 := []string{}

	expected := []string{"apple", "banana"}

	result := difference(slice1, slice2)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestDifferenceEmptyFirstSlice(t *testing.T) {
	slice1 := []string{}
	slice2 := []string{"apple", "banana"}

	expected := []string{}

	result := difference(slice1, slice2)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestDifferenceIdenticalSlices(t *testing.T) {
	slice1 := []string{"apple", "banana"}
	slice2 := []string{"apple", "banana"}

	expected := []string{}

	result := difference(slice1, slice2)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestDifferenceNoCommonElements(t *testing.T) {
	slice1 := []string{"apple", "banana"}
	slice2 := []string{"cherry", "date"}

	expected := []string{"apple", "banana"}

	result := difference(slice1, slice2)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestDifferenceDuplicates(t *testing.T) {
	slice1 := []string{"apple", "apple", "banana"}
	slice2 := []string{"banana"}

	expected := []string{"apple", "apple"}

	result := difference(slice1, slice2)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}
