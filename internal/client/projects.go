package client

// Projects over /v1/projects (backend app/routers/v1_projects.py and
// app/models/project.py): a project is a notebook with project details.

type ProjectMilestone struct {
	ID    string  `json:"id"`
	Title string  `json:"title"`
	DueAt *string `json:"due_at"`
	Done  bool    `json:"done"`
}

type ProjectColumn struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Done  bool   `json:"done"`
}

type Project struct {
	Status     string             `json:"status"`
	Goal       *string            `json:"goal"`
	StartAt    *string            `json:"start_at"`
	DueAt      *string            `json:"due_at"`
	Milestones []ProjectMilestone `json:"milestones"`
	Columns    []ProjectColumn    `json:"columns"`
}

type ProjectListResponse struct {
	Projects []Folder `json:"projects"`
	Total    int      `json:"total"`
}

type ProjectResponse struct {
	Folder Folder `json:"folder"`
	Tasks  []Task `json:"tasks"`
}
