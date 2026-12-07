package storage

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestNewFileStorage(t *testing.T) {
	testTable := []struct {
		name        string
		fileContent string
		wantErr     bool
		wantNextID  int
		wantTasks   int
	}{
		{"файл не существует", "", false, 0, 0},
		{
			"валидный файл",
			`{"next_id":2,"tasks":[{"id":1,"title":"Golang","done":false}]}`,
			false, 2, 1,
		},
		{"невалидный JSON", "{broken", true, 0, 0},
	}

	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "tasks.json")
			if testCase.fileContent != "" {
				if err := os.WriteFile(path, []byte(testCase.fileContent), 0644); err != nil {
					t.Fatalf("setup: %v", err)
				}
			}

			fs, err := NewFileStorage(path)
			if testCase.wantErr {
				if err == nil {
					t.Fatalf("ожидалась ошибка, получили nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if fs.mem.nextID != testCase.wantNextID {
				t.Errorf("nextID = %d, ожидался %d", fs.mem.nextID, testCase.wantNextID)
			}
			if len(fs.mem.tasks) != testCase.wantTasks {
				t.Errorf("tasks = %d, ожидалось %d", len(fs.mem.tasks), testCase.wantTasks)
			}
		})
	}
}

func TestFileStorageAdd(t *testing.T) {
	testTable := []struct {
		name  string
		title string
		err   error
	}{
		{"обычный заголовок", "Golang", nil},
		{"пустой заголовок", "", ErrTitleEmpty},
		{"пробелы", "     ", ErrTitleEmpty},
	}

	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "tasks.json")
			fs, err := NewFileStorage(path)
			if err != nil {
				t.Fatalf("setup: %v", err)
			}

			task, err := fs.Add(testCase.title)
			if !errors.Is(err, testCase.err) {
				t.Fatalf("err = %v, ожидалась %v", err, testCase.err)
			}

			if testCase.err != nil {
				if _, statErr := os.Stat(path); !errors.Is(statErr, os.ErrNotExist) {
					t.Errorf("файл создан при ошибочном Add")
				}
				return
			}

			if task.ID != 1 {
				t.Errorf("ID = %d, ожидался 1", task.ID)
			}
			if task.Title != testCase.title {
				t.Errorf("Title = %q, ожидался %q", task.Title, testCase.title)
			}

			fd := readFileData(t, path)
			if fd.NextID != 1 {
				t.Errorf("next_id в файле = %d, ожидался 1", fd.NextID)
			}
			if len(fd.Tasks) != 1 || fd.Tasks[0].Title != testCase.title {
				t.Errorf("tasks в файле = %+v, ожидалась одна задача %q", fd.Tasks, testCase.title)
			}
		})
	}
}

func TestFileStorageAdd_SaveError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "no_such_dir", "tasks.json")

	fs, err := NewFileStorage(path)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	_, err = fs.Add("Golang")
	if err == nil {
		t.Fatalf("ожидалась ошибка записи, получили nil")
	}
}

func TestFileStorageList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	data := `{"next_id":3,"tasks":[{"id":1,"title":"A","done":false},{"id":2,"title":"B","done":true}]}`
	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	fs, err := NewFileStorage(path)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	tasks := fs.List()
	if len(tasks) != 2 {
		t.Fatalf("len(tasks) = %d, ожидалось 2", len(tasks))
	}
	if tasks[0].Title != "A" || tasks[1].Title != "B" {
		t.Errorf("tasks = %+v, ожидались A и B", tasks)
	}
}

func TestFileStorageMarkDone(t *testing.T) {
	testTable := []struct {
		name string
		id   int
		err  error
	}{
		{"id 1", 1, nil},
		{"id -321", -321, ErrNotFound},
		{"id 0", 0, ErrNotFound},
	}

	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "tasks.json")
			fs := newFileStorageWithTask(t, path)

			err := fs.MarkDone(testCase.id)
			if !errors.Is(err, testCase.err) {
				t.Fatalf("err = %v, ожидалась %v", err, testCase.err)
			}
			if testCase.err != nil {
				return
			}

			if !fs.mem.tasks[0].Done {
				t.Errorf("в памяти Done = false, ожидалось true")
			}
			fd := readFileData(t, path)
			if !fd.Tasks[0].Done {
				t.Errorf("в файле Done = false, ожидалось true")
			}
		})
	}
}

func TestFileStorageDelete(t *testing.T) {
	testTable := []struct {
		name string
		id   int
		err  error
	}{
		{"id 1", 1, nil},
		{"id -321", -321, ErrNotFound},
		{"id 0", 0, ErrNotFound},
	}

	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "tasks.json")
			fs := newFileStorageWithTask(t, path)

			err := fs.Delete(testCase.id)
			if !errors.Is(err, testCase.err) {
				t.Fatalf("err = %v, ожидалась %v", err, testCase.err)
			}
			if testCase.err != nil {
				return
			}

			if len(fs.mem.tasks) != 0 {
				t.Errorf("в памяти tasks = %d, ожидалось 0", len(fs.mem.tasks))
			}
			fd := readFileData(t, path)
			if len(fd.Tasks) != 0 {
				t.Errorf("в файле tasks = %d, ожидалось 0", len(fd.Tasks))
			}
		})
	}
}

func newFileStorageWithTask(t *testing.T, path string) *FileStorage {
	t.Helper()
	fs, err := NewFileStorage(path)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	fs.mem.tasks = []Task{{1, "Golang", false}}
	fs.mem.nextID = 2
	if err := fs.save(); err != nil {
		t.Fatalf("setup save: %v", err)
	}
	return fs
}

func readFileData(t *testing.T, path string) fileData {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("чтение файла: %v", err)
	}
	var fd fileData
	if err := json.Unmarshal(data, &fd); err != nil {
		t.Fatalf("разбор файла: %v", err)
	}
	return fd
}
