
package main

import "testing"

func TestGenerateRandomNumbers(t *testing.T) {
	count := 10

	ch := generateRandomNumbers(count)

	generatedCount := 0

	for number := range ch {
		generatedCount++

		if number < 0 || number >= 100 {
			t.Errorf("Число %d находится вне диапазона от 0 до 99", number)
		}
	}

	if generatedCount != count {
		t.Errorf("Ожидалось %d чисел, получено %d", count, generatedCount)
	}
}

func TestUnbufferedChannel(t *testing.T) {
	ch := generateRandomNumbers(1)

	if cap(ch) != 0 {
		t.Errorf("Ожидался небуферизированный канал, ёмкость: %d", cap(ch))
	}

	for range ch {
	}
}

func TestGenerateZeroNumbers(t *testing.T) {
	ch := generateRandomNumbers(0)

	generatedCount := 0

	for range ch {
		generatedCount++
	}

	if generatedCount != 0 {
		t.Errorf("Ожидалось 0 чисел, получено %d", generatedCount)
	}
}

func TestGenerateNegativeCount(t *testing.T) {
	ch := generateRandomNumbers(-5)

	generatedCount := 0

	for range ch {
		generatedCount++
	}

	if generatedCount != 0 {
		t.Errorf("Ожидалось 0 чисел, получено %d", generatedCount)
	}
}
