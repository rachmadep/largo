package search

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/model"
	lsearch "go.laravel.com/search"
	"go.laravel.com/tracing"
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

	term := strings.TrimSpace(query.Q)
	user := models.CurrentUser(r)

	ctx, span := tracing.Start(r, "workspace.search", "user.id", user.ID, "has_term", term != "")
	defer span.End()

	accessibleIDs, err := models.AccessibleProjectIDs(ctx, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	if term == "" {
		return recentResults(ctx, user.ID, accessibleIDs)
	}

	projects := []models.Project{}
	if len(accessibleIDs) > 0 {
		projects, err = lsearch.Query[models.Project](term).
			WhereIn("id", accessibleIDs).
			OrderByDesc("updated_at").
			Limit(8).
			Get(ctx)
		if err != nil {
			return web.Fail(err)
		}
		if len(projects) > 0 {
			pIDs := make([]int64, 0, len(projects))
			for _, p := range projects {
				pIDs = append(pIDs, p.ID)
			}
			projects, err = model.Query[models.Project]().
				WhereIn("id", pIDs).
				WithCount("tasks").
				OrderBy("name").
				Get(ctx)
			if err != nil {
				return web.Fail(err)
			}
		}
	}

	// Collect all accessible task IDs to enforce strict tenant isolation.
	accessibleTasksQuery := model.Query[models.Task]()
	if len(accessibleIDs) == 0 {
		accessibleTasksQuery = accessibleTasksQuery.WhereEq("user_id", user.ID)
	} else {
		accessibleTasksQuery = accessibleTasksQuery.WhereGroup(func(g *model.Builder[models.Task]) *model.Builder[models.Task] {
			return g.WhereEq("user_id", user.ID).
				OrWhereGroup(func(g *model.Builder[models.Task]) *model.Builder[models.Task] {
					return g.WhereIn("project_id", accessibleIDs)
				})
		})
	}

	allAccessibleTasks, err := accessibleTasksQuery.Get(ctx)
	if err != nil {
		return web.Fail(err)
	}

	accessibleTaskIDs := make([]int64, 0, len(allAccessibleTasks))
	for _, t := range allAccessibleTasks {
		accessibleTaskIDs = append(accessibleTaskIDs, t.ID)
	}

	matchedTaskIDs := make([]int64, 0, 10)
	if len(accessibleTaskIDs) > 0 {
		directTasks, err := lsearch.Query[models.Task](term).
			WhereIn("id", accessibleTaskIDs).
			OrderByDesc("updated_at").
			Limit(10).
			Get(ctx)
		if err != nil {
			return web.Fail(err)
		}
		for _, t := range directTasks {
			if !slices.Contains(matchedTaskIDs, t.ID) {
				matchedTaskIDs = append(matchedTaskIDs, t.ID)
			}
		}

		// Also match tasks whose comment bodies match the full-text search query.
		if len(matchedTaskIDs) < 10 {
			commentHits, err := lsearch.Query[models.Comment](term).
				WhereIn("task_id", accessibleTaskIDs).
				Limit(20).
				Get(ctx)
			if err != nil {
				return web.Fail(err)
			}
			for _, c := range commentHits {
				if !slices.Contains(matchedTaskIDs, c.TaskID) {
					matchedTaskIDs = append(matchedTaskIDs, c.TaskID)
				}
				if len(matchedTaskIDs) >= 10 {
					break
				}
			}
		}
	}

	tasks := []models.Task{}
	if len(matchedTaskIDs) > 0 {
		tasks, err = model.Query[models.Task]().
			WhereIn("id", matchedTaskIDs).
			With("project").
			OrderByDesc("updated_at").
			OrderByDesc("id").
			Get(ctx)
		if err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(map[string]any{
		"projects": projects,
		"tasks":    tasks,
	})
}

func recentResults(ctx context.Context, userID int64, accessibleIDs []int64) *web.Response {
	projects := []models.Project{}
	var err error
	if len(accessibleIDs) > 0 {
		projects, err = model.Query[models.Project]().
			WhereIn("id", accessibleIDs).
			WithCount("tasks").
			OrderBy("name").
			OrderBy("id").
			Limit(8).
			Get(ctx)
		if err != nil {
			return web.Fail(err)
		}
	}

	taskQuery := model.Query[models.Task]()
	if len(accessibleIDs) == 0 {
		taskQuery = taskQuery.WhereEq("user_id", userID)
	} else {
		taskQuery = taskQuery.WhereGroup(func(g *model.Builder[models.Task]) *model.Builder[models.Task] {
			return g.WhereEq("user_id", userID).
				OrWhereGroup(func(g *model.Builder[models.Task]) *model.Builder[models.Task] {
					return g.WhereIn("project_id", accessibleIDs)
				})
		})
	}

	tasks, err := taskQuery.
		With("project").
		OrderByDesc("updated_at").
		OrderByDesc("id").
		Limit(10).
		Get(ctx)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"projects": projects,
		"tasks":    tasks,
	})
}
