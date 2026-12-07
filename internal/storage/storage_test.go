package storage

import (
	"errors"
	"testing"
)

func TestAdd(t *testing.T) {

	testTable := []struct {
		name  string
		title string
		err   error
	}{
		{
			"обычный заголовок",
			"Golang",
			nil,
		},
		{
			"пустой заголовок",
			"",
			ErrTitleEmpty,
		},
		{
			"пробелы",
			"     ",
			ErrTitleEmpty,
		},
	}

	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			s := &MemoryStorage{}
			_, err := s.Add(testCase.title)

			if !errors.Is(err, testCase.err) {
				t.Fatalf("err = %v, ожидалась %v", err, testCase.err)
			}
			if testCase.err == nil && len(s.tasks) != 1 {
				t.Errorf("задача не сохранена, tasks=%d", len(s.tasks))
			}
		})
	}
}

func TestGet(t *testing.T) {
	testTable := []struct {
		name string
		id   int
		err  error
	}{
		{
			"id 1",
			1,
			nil,
		},
		{
			"id -321",
			-321,
			ErrNotFound,
		},
		{
			"id 0",
			0,
			ErrNotFound,
		},
	}
	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			s := &MemoryStorage{[]Task{Task{1, "Golang", false}}, 2}
			_, err := s.Get(testCase.id)
			if !errors.Is(err, testCase.err) {
				t.Fatalf("err = %v, ожидалась %v", err, testCase.err)
			}
		})
	}
}

func TestMarkDone(t *testing.T) {
	testTable := []struct {
		name string
		id   int
		err  error
	}{
		{
			"id 1",
			1,
			nil,
		},
		{
			"id -321",
			-321,
			ErrNotFound,
		},
		{
			"id 0",
			0,
			ErrNotFound,
		},
	}
	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			s := &MemoryStorage{[]Task{Task{1, "Golang", false}}, 2}
			err := s.MarkDone(testCase.id)
			if !errors.Is(err, testCase.err) {
				t.Fatalf("err = %v, ожидалась %v", err, testCase.err)
			}
		})
	}
}

func TestDelete(t *testing.T) {
	testTable := []struct {
		name string
		id   int
		err  error
	}{
		{
			"id 1",
			1,
			nil,
		},
		{
			"id -321",
			-321,
			ErrNotFound,
		},
		{
			"id 0",
			0,
			ErrNotFound,
		},
	}
	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			s := &MemoryStorage{[]Task{Task{1, "Golang", false}}, 2}
			err := s.Delete(testCase.id)
			if !errors.Is(err, testCase.err) {
				t.Fatalf("err = %v, ожидалась %v", err, testCase.err)
			}
		})
	}
}

func TestString(t *testing.T) {
	testTable := []struct {
		name   string
		result string
	}{
		{
			"вывод",
			"[ ] 1. Golang",
		},
	}
	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			s := Task{1, "Golang", false}
			result := s.String()
			if result != "[ ] 1. Golang" {
				t.Fatalf("вывод работает некоректно")
			}
		})
	}
}
