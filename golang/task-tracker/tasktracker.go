package tasktracker

import (
	"errors"
	"fmt"
	"slices"
)

var ErrTaskNotFound = errors.New("task not found")

type Task struct {
	ID          int
	Description string
}

type Tracker struct {
	lastAssignedID int
	tasks          []Task
}

func (t *Tracker) List() []Task {
	return append([]Task{}, t.tasks...)
}

func (t *Tracker) Add(description string) Task {
	t.lastAssignedID++
	task := Task{ID: t.lastAssignedID, Description: description}
	t.tasks = append(t.tasks, task)
	return task
}

func (t *Tracker) Update(id int, description string) (Task, error) {
	i := t.indexOf(id)
	if i == -1 {
		return Task{}, fmt.Errorf("updating task %d: %w", id, ErrTaskNotFound)
	}
	t.tasks[i].Description = description
	return t.tasks[i], nil
}

func (t *Tracker) Delete(id int) (Task, error) {
	i := t.indexOf(id)
	if i == -1 {
		return Task{}, fmt.Errorf("deleting task %d: %w", id, ErrTaskNotFound)
	}
	task := t.tasks[i]
	t.tasks = slices.Delete(t.tasks, i, i+1)
	return task, nil
}

func (t *Tracker) indexOf(id int) int {
	return slices.IndexFunc(t.tasks, func(task Task) bool {
		return task.ID == id
	})
}
