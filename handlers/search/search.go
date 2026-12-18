package search

import (
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Query struct {
	Q string `json:"q"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[Query]()
	if err != nil {
		return web.Fail(err)
	}

	term := strings.ToLower(strings.TrimSpace(query.Q))
	user := models.CurrentUser(r)

	accessibleIDs, err := models.AccessibleProjectIDs(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	allProjects := []models.Project{}
	if len(accessibleIDs) > 0 {
		allProjects, err = model.Query[models.Project]().
			WhereIn("id", accessibleIDs).
			WithCount("tasks").
			OrderBy("name").
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	projects := make([]models.Project, 0, len(allProjects))
	for _, project := range allProjects {
		if term == "" || containsFold(project.Name, term) ||
			(project.Description != nil && containsFold(*project.Description, term)) {
			projects = append(projects, project)
		}
		if len(projects) >= 8 {
			break
		}
	}

	taskQuery := model.Query[models.Task]()
	if len(accessibleIDs) == 0 {
		taskQuery = taskQuery.WhereEq("user_id", user.ID)
	} else {
		taskQuery = taskQuery.WhereGroup(func(g *model.Builder[models.Task]) *model.Builder[models.Task] {
			return g.WhereEq("user_id", user.ID).
				OrWhereGroup(func(g *model.Builder[models.Task]) *model.Builder[models.Task] {
					return g.WhereIn("project_id", accessibleIDs)
				})
		})
	}

	allTasks, err := taskQuery.
		With("project").
		OrderByDesc("updated_at").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	tasks := make([]models.Task, 0, 10)
	for _, task := range allTasks {
		if term == "" || containsFold(task.Title, term) ||
			(task.Description != nil && containsFold(*task.Description, term)) ||
			(task.Project != nil && containsFold(task.Project.Name, term)) {
			tasks = append(tasks, task)
		}
		if len(tasks) >= 10 {
			break
		}
	}

	return web.JSON(map[string]any{
		"projects": projects,
		"tasks":    tasks,
	})
}

func containsFold(haystack, needleLower string) bool {
	return strings.Contains(strings.ToLower(haystack), needleLower)
}
