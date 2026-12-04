package tasktracker_test

import (
	"testing"

	tasktracker "github.com/ctgardner/roadmapsh/golang/task-tracker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestUpdate(t *testing.T) {
	testCases := []struct {
		desc             string
		tracker          *tasktracker.Tracker
		givenID          int
		givenDescription string
		wantTask         tasktracker.Task
		wantTasks        []tasktracker.Task
	}{
		{
			desc:             "change description to empty string",
			tracker:          newTrackerWith("task one", "task two", "task three"),
			givenID:          2,
			givenDescription: "",
			wantTask:         tasktracker.Task{ID: 2, Description: ""},
			wantTasks: []tasktracker.Task{
				{ID: 1, Description: "task one"},
				{ID: 2, Description: ""},
				{ID: 3, Description: "task three"},
			},
		},
		{
			desc:             "change description to non-empty string",
			tracker:          newTrackerWith("task one", "task two", "task three"),
			givenID:          2,
			givenDescription: "new description",
			wantTask:         tasktracker.Task{ID: 2, Description: "new description"},
			wantTasks: []tasktracker.Task{
				{ID: 1, Description: "task one"},
				{ID: 2, Description: "new description"},
				{ID: 3, Description: "task three"},
			},
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			gotTask, err := tC.tracker.Update(tC.givenID, tC.givenDescription)
			require.NoError(t, err)
			assert.Equal(t, tC.wantTask, gotTask)
			gotTasks := tC.tracker.List()
			assert.Equal(t, tC.wantTasks, gotTasks)
		})
	}
}

func TestUpdateErrors(t *testing.T) {
	testCases := []struct {
		desc             string
		tracker          *tasktracker.Tracker
		givenID          int
		givenDescription string
		wantError        error
		wantTasks        []tasktracker.Task
	}{
		{
			desc:             "can't update empty tracker",
			tracker:          newTrackerWith(),
			givenID:          4,
			givenDescription: "new description",
			wantError:        tasktracker.ErrTaskNotFound,
			wantTasks:        []tasktracker.Task{},
		},
		{
			desc:             "can't update missing task",
			tracker:          newTrackerWith("task one", "task two", "task three"),
			givenID:          4,
			givenDescription: "new description",
			wantError:        tasktracker.ErrTaskNotFound,
			wantTasks: []tasktracker.Task{
				{ID: 1, Description: "task one"},
				{ID: 2, Description: "task two"},
				{ID: 3, Description: "task three"},
			},
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			gotTask, err := tC.tracker.Update(tC.givenID, tC.givenDescription)
			require.ErrorIs(t, err, tC.wantError)
			assert.Zero(t, gotTask)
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
