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
