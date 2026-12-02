package main

import (
	"reflect"
	"testing"
)

func TestAdd(t *testing.T) {
	users := StringIntMap{}

	users.Add("Иван", 25)

	expected := map[string]int{
		"Иван": 25,
	}

	if !reflect.DeepEqual(users.data, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, users.data)
	}
}

func TestRemove(t *testing.T) {
	users := StringIntMap{}

	users.Add("Иван", 25)
	users.Add("Роман", 30)

	users.Remove("Иван")

	if users.Exists("Иван") {
		t.Error("Ключ Иван должен быть удалён")
	}

	if !users.Exists("Роман") {
		t.Error("Ключ Роман должен остаться")
	}
}

func TestCopy(t *testing.T) {
	users := StringIntMap{}

	users.Add("Иван", 25)
	users.Add("Роман", 30)

	copied := users.Copy()

	expected := map[string]int{
		"Иван":  25,
		"Роман": 30,
	}

	if !reflect.DeepEqual(copied, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, copied)
	}

	copied["Иван"] = 100

	value, _ := users.Get("Иван")

	if value != 25 {
		t.Error("Изменение копии не должно влиять на оригинал")
	}
}

func TestExists(t *testing.T) {
	users := StringIntMap{}

	users.Add("Иван", 25)

	if !users.Exists("Иван") {
		t.Error("Ключ Иван должен существовать")
	}

	if users.Exists("Сергей") {
		t.Error("Ключ Сергей не должен существовать")
	}
}

func TestGet(t *testing.T) {
	users := StringIntMap{}

	users.Add("Иван", 25)

	value, exists := users.Get("Иван")

	if !exists {
		t.Fatal("Ключ Иван должен существовать")
	}

	if value != 25 {
		t.Errorf("Ожидалось 25, получено %d", value)
	}
}
