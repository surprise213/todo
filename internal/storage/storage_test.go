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
			if testCase.err == nil && !s.tasks[0].Done {
				t.Errorf("статус не изменен, Done=%v", s.tasks[0].Done)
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
			l := len(s.tasks)
			err := s.Delete(testCase.id)
			if !errors.Is(err, testCase.err) {
				t.Fatalf("err = %v, ожидалась %v", err, testCase.err)
			}
			if testCase.err == nil && len(s.tasks) == l {
				t.Errorf("задача не удалена, tasks=%d", len(s.tasks))
			}
			if testCase.err != nil && len(s.tasks) != l {
				t.Errorf("список изменился при ошибке, tasks=%d", len(s.tasks))
			}
		})
	}
}

func TestString(t *testing.T) {
	testTable := []struct {
		name   string
		result string
		done   bool
	}{
		{
			"вывод false",
			"[ ] 1. Golang",
			false,
		},
		{
			"вывод true",
			"[x] 1. Golang",
			true,
		},
	}
	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			s := Task{1, "Golang", testCase.done}
			result := s.String()
			if result != testCase.result {
				t.Fatalf("got: %s, wants: %s", result, testCase.result)
			}
		})
	}
}
