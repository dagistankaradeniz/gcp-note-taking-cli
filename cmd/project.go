package cmd

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/client"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/output"
	"github.com/dagistankaradeniz/gcp-note-taking-cli/internal/zkcrypto"
	"github.com/spf13/cobra"
)

// Projects over /v1/projects (backend app/routers/v1_projects.py),
// read-only: a project is a notebook with a status, goal, dates,
// milestones and board columns, plus the tasks on its board. Plus plan or
// higher. A Zero-Knowledge account's goal, milestone names and column
// names arrive sealed and are opened here.

var projectCmd = &cobra.Command{
	Use:     "project",
	Aliases: []string{"projects"},
	Short:   "List projects and show one with its board",
}

var projectListCmd = &cobra.Command{
	Use:   "list",
	Short: "List projects",
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		dek, err := resolveZkDek(c)
		if err != nil {
			return err
		}
		var resp client.ProjectListResponse
		if err := c.Do("GET", "/v1/projects", nil, nil, &resp); err != nil {
			return err
		}
		for i := range resp.Projects {
			decryptFolderZK(dek, &resp.Projects[i])
			decryptProjectZK(dek, resp.Projects[i].Project)
		}
		if jsonOutput {
			return output.JSON(resp)
		}
		if len(resp.Projects) == 0 {
			fmt.Println("No projects.")
			return nil
		}
		rows := make([][]string, 0, len(resp.Projects))
		for _, f := range resp.Projects {
			p := f.Project
			rows = append(rows, []string{f.ID, f.Name, projectStatusLabel(p.Status), ptr(p.DueAt), milestoneCount(p)})
		}
		output.Table([]string{"ID", "NAME", "STATUS", "DUE", "MILESTONES"}, rows)
		return nil
	},
}

var projectShowCmd = &cobra.Command{
	Use:     "show <id>",
	Aliases: []string{"get"},
	Short:   "Show a project: its details, milestones and board",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		dek, err := resolveZkDek(c)
		if err != nil {
			return err
		}
		var resp client.ProjectResponse
		if err := c.Do("GET", "/v1/projects/"+url.PathEscape(args[0]), nil, nil, &resp); err != nil {
			return err
		}
		decryptFolderZK(dek, &resp.Folder)
		decryptProjectZK(dek, resp.Folder.Project)
		for i := range resp.Tasks {
			decryptTaskZK(dek, &resp.Tasks[i])
		}
		if jsonOutput {
			return output.JSON(resp)
		}
		printProject(resp)
		return nil
	},
}

func init() {
	projectCmd.AddCommand(projectListCmd, projectShowCmd)
	rootCmd.AddCommand(projectCmd)
}

func projectStatusLabel(status string) string {
	switch status {
	case "planned":
		return "Planned"
	case "on_hold":
		return "On hold"
	case "done":
		return "Done"
	default:
		return "Active"
	}
}

func milestoneCount(p *client.Project) string {
	if p == nil || len(p.Milestones) == 0 {
		return ""
	}
	done := 0
	for _, m := range p.Milestones {
		if m.Done {
			done++
		}
	}
	return strconv.Itoa(done) + "/" + strconv.Itoa(len(p.Milestones))
}

// projectColumnOf is where the board shows a task: its column, else the
// done column when completed, else the first column that isn't done (the
// web app's taskColumnId).
func projectColumnOf(p *client.Project, t client.Task) string {
	if t.ColumnID != nil {
		for _, col := range p.Columns {
			if col.ID == *t.ColumnID {
				return col.ID
			}
		}
	}
	first, done := "", ""
	for _, col := range p.Columns {
		if col.Done && done == "" {
			done = col.ID
		}
		if !col.Done && first == "" {
			first = col.ID
		}
	}
	if first == "" && len(p.Columns) > 0 {
		first = p.Columns[0].ID
	}
	if t.Completed && done != "" {
		return done
	}
	return first
}

func printProject(resp client.ProjectResponse) {
	f, p := resp.Folder, resp.Folder.Project
	if p == nil {
		fmt.Println(f.Name)
		return
	}
	fmt.Println(f.Name)
	fmt.Println()
	fmt.Printf("Status:      %s\n", projectStatusLabel(p.Status))
	if p.Goal != nil && *p.Goal != "" {
		fmt.Printf("Goal:        %s\n", *p.Goal)
	}
	if p.StartAt != nil {
		fmt.Printf("Starts:      %s\n", *p.StartAt)
	}
	if p.DueAt != nil {
		fmt.Printf("Due:         %s\n", *p.DueAt)
	}
	done := 0
	for _, t := range resp.Tasks {
		if t.Completed {
			done++
		}
	}
	fmt.Printf("Tasks:       %d of %d done\n", done, len(resp.Tasks))

	if len(p.Milestones) > 0 {
		fmt.Println("\nMilestones")
		for _, m := range p.Milestones {
			mark := "☐"
			if m.Done {
				mark = "☑"
			}
			due := ""
			if m.DueAt != nil {
				due = "  (due " + *m.DueAt + ")"
			}
			fmt.Printf("  %s %s%s\n", mark, m.Title, due)
		}
	}

	byColumn := map[string][]client.Task{}
	for _, t := range resp.Tasks {
		id := projectColumnOf(p, t)
		byColumn[id] = append(byColumn[id], t)
	}
	for _, col := range p.Columns {
		tasks := byColumn[col.ID]
		fmt.Printf("\n%s (%d)\n", col.Label, len(tasks))
		for _, t := range tasks {
			line := "  - " + t.Title
			if due := formatDue(t); due != "" {
				line += "  (" + due + ")"
			}
			fmt.Println(strings.TrimRight(line, " "))
		}
	}
}

// decryptProjectZK opens a Zero-Knowledge project's goal, milestone names
// and column names in place (a no-op when dek is nil or there's no
// project). They share one bind, separate from the notebook name's; a
// field that doesn't open shows zkUnreadableText.
func decryptProjectZK(dek []byte, p *client.Project) {
	if dek == nil || p == nil {
		return
	}
	open := zkcrypto.NewOpener(dek, "folder")
	read := func(field, value string) string {
		if value == "" {
			return value
		}
		if s, err := open.String(field, value); err == nil {
			return s
		}
		return zkUnreadableText
	}
	if p.Goal != nil {
		g := read("project_goal", *p.Goal)
		p.Goal = &g
	}
	for i := range p.Milestones {
		p.Milestones[i].Title = read("project_milestone", p.Milestones[i].Title)
	}
	for i := range p.Columns {
		p.Columns[i].Label = read("project_column", p.Columns[i].Label)
	}
}
