package tasktracker_test

import (
	"testing"

	tasktracker "github.com/ctgardner/roadmapsh/golang/task-tracker"
	"github.com/stretchr/testify/assert"
)

func TestList(t *testing.T) {
	tracker := newTrackerWith("task one", "task two", "task three")
	got := tracker.List()
	want := []tasktracker.Task{
		{ID: 1, Description: "task one"},
		{ID: 2, Description: "task two"},
		{ID: 3, Description: "task three"},
	}
	assert.Equal(t, want, got)
}

func TestListReturnsCopy(t *testing.T) {
	tracker := newTrackerWith("task one")
	tracker.List()[0].Description = "mutated task"
	got := tracker.List()
	want := []tasktracker.Task{{ID: 1, Description: "task one"}}
	assert.Equal(t, want, got)
}

func TestListReturnsEmptySlice(t *testing.T) {
	tracker := tasktracker.Tracker{}
	got := tracker.List()
	want := []tasktracker.Task{}
	assert.Equal(t, want, got)
}

func TestAdd(t *testing.T) {
	testCases := []struct {
		desc      string
		tracker   *tasktracker.Tracker
		given     string
		wantTask  tasktracker.Task
		wantTasks []tasktracker.Task
	}{
		{
			desc:      "empty string",
			tracker:   newTrackerWith(),
			given:     "",
			wantTask:  tasktracker.Task{ID: 1, Description: ""},
			wantTasks: []tasktracker.Task{{ID: 1, Description: ""}},
		},
		{
			desc:      "non-empty string",
			tracker:   newTrackerWith(),
			given:     "task one",
			wantTask:  tasktracker.Task{ID: 1, Description: "task one"},
			wantTasks: []tasktracker.Task{{ID: 1, Description: "task one"}},
		},
		{
			desc:     "populated tracker",
			tracker:  newTrackerWith("task one"),
			given:    "task two",
			wantTask: tasktracker.Task{ID: 2, Description: "task two"},
			wantTasks: []tasktracker.Task{
				{ID: 1, Description: "task one"},
				{ID: 2, Description: "task two"},
			},
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			gotTask := tC.tracker.Add(tC.given)
			assert.Equal(t, tC.wantTask, gotTask)
			gotTasks := tC.tracker.List()
			assert.Equal(t, tC.wantTasks, gotTasks)
		})
	}
}

func newTrackerWith(taskDescriptions ...string) *tasktracker.Tracker {
	tracker := tasktracker.Tracker{}
	for _, s := range taskDescriptions {
		tracker.Add(s)
	}
	return &tracker
}
