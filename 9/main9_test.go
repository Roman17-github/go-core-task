package main

import (
	"reflect"
	"testing"
)

func TestPipeline(t *testing.T) {
	input := make(chan uint8, 4)

	input <- 2
	input <- 3
	input <- 4
	input <- 5

	close(input)

	output := pipeline(input)

	var got []float64

	for result := range output {
		got = append(got, result)
	}

	expected := []float64{8, 27, 64, 125}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("ожидалось %v, получено %v", expected, got)
	}
}

func TestPipelineEmptyInput(t *testing.T) {
	input := make(chan uint8)
	close(input)

	output := pipeline(input)

	var got []float64

	for result := range output {
		got = append(got, result)
	}

	if len(got) != 0 {
		t.Errorf("ожидался пустой результат, получено %v", got)
	}
}

func TestPipelineZero(t *testing.T) {
	input := make(chan uint8, 1)

	input <- 0
	close(input)

	output := pipeline(input)

	got := <-output

	if got != 0 {
		t.Errorf("ожидалось 0, получено %v", got)
	}
}

func TestPipelineMaxUint8(t *testing.T) {
	input := make(chan uint8, 1)

	input <- 255
	close(input)

	output := pipeline(input)

	got := <-output
	expected := float64(255) * float64(255) * float64(255)

	if got != expected {
		t.Errorf("ожидалось %v, получено %v", expected, got)
	}
}
