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
	{Name: "0001_01_01_000007_create_subtasks_table", Run: createSubtasksTable},
	{Name: "0001_01_01_000008_create_comments_table", Run: createCommentsTable},
	{Name: "0001_01_01_000009_create_attachments_table", Run: createAttachmentsTable},
	{Name: "0001_01_01_000010_create_notifications_table", Run: createNotificationsTable},
	{Name: "0001_01_01_000011_create_project_members_table", Run: createProjectMembersTable},
	{Name: "0001_01_01_000012_add_assignee_id_to_tasks_table", Run: addAssigneeIDToTasksTable},
	{Name: "0001_01_01_000013_create_activity_logs_table", Run: createActivityLogsTable},
	{Name: "0001_01_01_000014_create_project_invitations_table", Run: createProjectInvitationsTable},
	{Name: "0001_01_01_000015_create_api_tokens_table", Run: createAPITokensTable},
	{Name: "0001_01_01_000016_create_labels_tables", Run: createLabelsTables},
	{Name: "0001_01_01_000017_create_workflow_tables", Run: createWorkflowTables},
	{Name: "0001_01_01_000018_create_workspace_exports_table", Run: createWorkspaceExportsTable},
	{Name: "0001_01_01_000019_create_features_table", Run: createFeaturesTable},
	{Name: "0001_01_01_000020_create_webhooks_tables", Run: createWebhooksTables},
	{Name: "0001_01_01_000021_add_social_login_to_users_table", Run: addSocialLoginToUsersTable},
	{Name: "0001_01_01_000022_add_fulltext_indexes", Run: addFullTextIndexes},
	{Name: "0001_01_01_000023_add_recurrence_to_tasks_table", Run: addRecurrenceToTasksTable},
	{Name: "0001_01_01_000024_create_templates_table", Run: createTemplatesTable},
	{Name: "0001_01_01_000025_create_time_entries_table", Run: createTimeEntriesTable},
	{Name: "0001_01_01_000026_create_workspaces_tables", Run: createWorkspacesTables},
}
