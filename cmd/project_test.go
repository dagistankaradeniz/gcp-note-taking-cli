package cmd

import (
	"testing"

	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/client"
)

func TestProjectColumnOf(t *testing.T) {
	p := &client.Project{Columns: []client.ProjectColumn{
		{ID: "todo"}, {ID: "doing"}, {ID: "done", Done: true},
	}}
	doing, gone := "doing", "gone"
	cases := []struct {
		name string
		task client.Task
		want string
	}{
		{"its column", client.Task{ColumnID: &doing}, "doing"},
		{"no column", client.Task{}, "todo"},
		{"unknown column", client.Task{ColumnID: &gone}, "todo"},
		{"completed, no column", client.Task{Completed: true}, "done"},
	}
	for _, tc := range cases {
		if got := projectColumnOf(p, tc.task); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestMilestoneCount(t *testing.T) {
	p := &client.Project{Milestones: []client.ProjectMilestone{{Done: true}, {}}}
	if got := milestoneCount(p); got != "1/2" {
		t.Errorf("got %q", got)
	}
	if got := milestoneCount(&client.Project{}); got != "" {
		t.Errorf("empty: got %q", got)
	}
}
