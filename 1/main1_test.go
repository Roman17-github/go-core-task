package main

import "testing"

func TestConvertToString(t *testing.T) {
	result := convertToString(42,
		052,
		0x2A,
		3.14,
		"Golang",
		true,
		1+2i)

	expected := "42 42 42 3.14 Golang true (1+2i)"

	if result != expected {
		t.Errorf("Ожидалось %q, получено %q", expected, result)
	}
}

func TestHashWithSalt(t *testing.T) {
	input := []rune("HelloWorld")

	result := hashWithSalt(input)

	if len(result) != 64 {
		t.Errorf("Ожидалась длина хэша 64 символа, получено %d", len(result))
	}

	if result == "" {
		t.Error("Хэш не должен быть пустым")
	}
}

func TestStringToRunes(t *testing.T) {
	input := "Golang"

	result := stringToRunes(input)

	expected := []rune("Golang")

	if string(result) != string(expected) {
		t.Errorf("Ожидалось %q, получено %q", string(expected), string(result))
	}
}

func TestStringToRunesUnicode(t *testing.T) {
	input := "Привет"

	result := stringToRunes(input)

	if string(result) != input {
		t.Errorf("Ожидалось %q, получено %q", input, string(result))
	}
}
