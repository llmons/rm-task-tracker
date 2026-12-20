package internal

import (
	"log"
	"slices"
	"sort"
	"time"
)

type handler struct {
	repo Repo
}

func NewHandler(repo Repo) *handler {
	return &handler{repo: repo}
}

func (h *handler) HandleAdd(description string) int {
	fp, tasks, err := h.repo.ReadTasksWithFp()
	if err != nil {
		log.Printf("h.repo.ReadTasksWithFp err:\n%v", err)
		return -1
	}
	defer func() {
		if err := fp.Close(); err != nil {
			log.Printf("fp.Close err:\n%v", err)
		}
	}()

	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].Id > tasks[j].Id
	})

	newId := 1
	if len(tasks) > 0 {
		newId = tasks[0].Id
	}
	newTask := Task{
		Id:          newId,
		Description: description,
		Status:      Status("todo"),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	tasks = append(tasks, newTask)

	err = h.repo.WriteTasksWithFp(fp, tasks)
	if err != nil {
		log.Printf("h.repo.WriteTasksWithFp err:\n%v", err)
	}

	return newId
}

func (h *handler) HandleUpdate(id int, newTaskDescription string) {
	fp, tasks, err := h.repo.ReadTasksWithFp()
	if err != nil {
		log.Printf("h.repo.ReadTasksWithFp err:\n%v", err)
	}
	defer func() {
		if err := fp.Close(); err != nil {
			log.Printf("fp.Close err:\n%v", err)
		}
	}()

	idx := slices.IndexFunc(tasks, func(task Task) bool {
		return task.Id == id
	})
	if idx == -1 {
		return
	}

	tasks[idx].Description = newTaskDescription
	tasks[idx].UpdatedAt = time.Now()

	err = h.repo.WriteTasksWithFp(fp, tasks)
	if err != nil {
		log.Printf("h.repo.WriteTasksWithFp err:\n%v", err)
	}
}

func (h *handler) HandleDelete(id int) {
	fp, tasks, err := h.repo.ReadTasksWithFp()
	if err != nil {
		log.Printf("h.repo.ReadTasksWithFp err:\n%v", err)
	}
	defer func() {
		if err := fp.Close(); err != nil {
			log.Printf("fp.Close err:\n%v", err)
		}
	}()

	idx := slices.IndexFunc(tasks, func(task Task) bool {
		return task.Id == id
	})
	if idx == -1 {
		return
	}

	tasks = slices.Delete(tasks, idx, idx)

	err = h.repo.WriteTasksWithFp(fp, tasks)
	if err != nil {
		log.Printf("h.repo.WriteTasksWithFp err:\n%v", err)
	}
}

func (h *handler) HandleMark(status Status, id int) {
	fp, tasks, err := h.repo.ReadTasksWithFp()
	if err != nil {
		log.Printf("h.repo.ReadTasksWithFp err:\n%v", err)
	}
	defer func() {
		if err := fp.Close(); err != nil {
			log.Printf("fp.Close err:\n%v", err)
		}
	}()

	idx := slices.IndexFunc(tasks, func(task Task) bool {
		return task.Id == id
	})
	if idx == -1 {
		return
	}

	tasks[idx].Status = status
	tasks[idx].UpdatedAt = time.Now()

	err = h.repo.WriteTasksWithFp(fp, tasks)
	if err != nil {
		log.Printf("h.repo.WriteTasksWithFp err:\n%v", err)
	}
}

func (h *handler) HandleListAll() []Task {
	tasks, err := h.repo.ReadTasks()
	if err != nil {
		log.Printf("h.repo.ReadTasks err:\n%v", err)
	}

	return tasks
}

func (h *handler) HandleListByStatus(status Status) []Task {
	tasks, err := h.repo.ReadTasks()
	if err != nil {
		log.Printf("h.repo.ReadTasks err:\n%v", err)
	}

	return slices.DeleteFunc(tasks, func(t Task) bool {
		return t.Status != status
	})
}
