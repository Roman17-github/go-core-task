package main

import (
	"reflect"
	"sort"
	"testing"
)

func createChannel(values []int) <-chan int {
	ch := make(chan int)

	go func() {
		defer close(ch)

		for _, value := range values {
			ch <- value
		}
	}()

	return ch
}

func TestMerge(t *testing.T) {
	ch1 := createChannel([]int{1, 2, 3})
	ch2 := createChannel([]int{4, 5, 6})
	ch3 := createChannel([]int{7, 8, 9})

	result := merge(ch1, ch2, ch3)

	var got []int

	for value := range result {
		got = append(got, value)
	}

	sort.Ints(got)

	expected := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("ожидалось %v, получено %v", expected, got)
	}
}

func TestMergeEmptyChannels(t *testing.T) {
	ch1 := createChannel([]int{})
	ch2 := createChannel([]int{})

	result := merge(ch1, ch2)

	var got []int

	for value := range result {
		got = append(got, value)
	}

	if len(got) != 0 {
		t.Errorf("ожидался пустой результат, получено %v", got)
	}
}

func TestMergeOneChannel(t *testing.T) {
	ch := createChannel([]int{10, 20, 30})

	result := merge(ch)

	var got []int

	for value := range result {
		got = append(got, value)
	}

	expected := []int{10, 20, 30}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("ожидалось %v, получено %v", expected, got)
	}
}
