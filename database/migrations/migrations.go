package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000004_create_tasks_table", Run: createTasksTable},
	{Name: "0001_01_01_000005_create_projects_table", Run: createProjectsTable},
	{Name: "0001_01_01_000006_add_project_id_to_tasks_table", Run: addProjectIDToTasksTable},
}
