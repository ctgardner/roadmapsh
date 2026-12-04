package tasktracker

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
