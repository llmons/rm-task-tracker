package internal

import (
	"os"
	"testing"
)

type mockRepo struct {
	readTasksFunc        func() ([]Task, error)
	readTasksWithFpFunc  func() (*os.File, []Task, error)
	writeTasksWithFpFunc func(*os.File, []Task) error
}

func (mr *mockRepo) ReadTasks() ([]Task, error) {
	if mr.readTasksFunc != nil {
		return mr.readTasksFunc()
	}
	return nil, nil
}

func (mr *mockRepo) ReadTasksWithFp() (*os.File, []Task, error) {
	if mr.readTasksWithFpFunc != nil {
		return mr.readTasksWithFpFunc()
	}
	return nil, nil, nil
}

func (mr *mockRepo) WriteTasksWithFp(fp *os.File, tasks []Task) error {
	if mr.writeTasksWithFpFunc != nil {
		return mr.writeTasksWithFpFunc(fp, tasks)
	}
	return nil
}

func TestHandleAdd(t *testing.T) {
	var readTasksWithFpFuncCalledCount int
	var writeTasksWithFpFuncCalledCount int
	var readRetFp *os.File
	var writeCalledFp *os.File

	var writeCalledTasks []Task

	fp, err := os.CreateTemp(t.TempDir(), "tasks-*.json")
	if err != nil {
		t.Fatalf("os.CreateTemp err: %v", err)
	}
	readRetFp = fp

	mr := mockRepo{
		readTasksWithFpFunc: func() (*os.File, []Task, error) {
			readTasksWithFpFuncCalledCount += 1
			return readRetFp, nil, nil
		},
		writeTasksWithFpFunc: func(fp *os.File, tasks []Task) error {
			writeCalledFp = fp
			writeCalledTasks = tasks
			writeTasksWithFpFuncCalledCount += 1
			return nil
		},
	}
	h := NewHandler(&mr)

	id := h.HandleAdd("description")

	if readTasksWithFpFuncCalledCount != 1 {
		t.Errorf("readTasksWithFp func called count = %v, expect 1", readTasksWithFpFuncCalledCount)
	}

	if writeTasksWithFpFuncCalledCount != 1 {
		t.Errorf("writeTasksWithFp func called count = %v, expect 1", writeTasksWithFpFuncCalledCount)
	}

	if writeCalledFp != readRetFp {
		t.Errorf("writeTasksWithFp func called fp = %v, expect %v", writeCalledFp, readRetFp)
	}

	if len(writeCalledTasks) != 1 {
		t.Errorf("writeCalledTasks func called tasks = %v, expect 1 task", writeCalledTasks)
	} else if got := writeCalledTasks[0]; got.Id != 1 || got.Description != "description" || got.Status != "todo" {
		t.Errorf("writeCalledTasks func called task = %+v, expect Id 1, Description \"description\", Status \"todo\"", got)
	}

	if id != 1 {
		t.Errorf("HandleAdd(\"description\") = %v, expect 1", id)
	}
}
