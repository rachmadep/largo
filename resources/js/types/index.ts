export type TaskStatus = 'todo' | 'in_progress' | 'done';
export type TaskPriority = 'low' | 'medium' | 'high';
export type RecurrenceRule = 'daily' | 'weekly' | 'monthly';
export type ProjectColor = 'indigo' | 'emerald' | 'amber' | 'rose' | 'sky' | 'violet' | 'zinc';
export type ProjectRole = 'member' | 'admin';

export interface User {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    provider?: string | null;
    current_workspace_id?: number | null;
    created_at: string;
    updated_at: string;
}

export interface WorkspaceMember {
    id: number;
    workspace_id: number;
    user_id: number;
    role: 'admin' | 'member';
    created_at: string;
    updated_at: string;
    user?: User | null;
}

export interface Workspace {
    id: number;
    owner_id: number;
    name: string;
    slug: string;
    color: ProjectColor;
    created_at: string;
    updated_at: string;
    owner?: User | null;
    members?: WorkspaceMember[];
}

export interface ProjectMember {
    id: number;
    project_id: number;
    user_id: number;
    role: ProjectRole;
    created_at: string;
    updated_at: string;
    user?: User | null;
}

export interface ProjectInvitation {
    id: number;
    project_id: number;
    inviter_id: number;
    email: string;
    role: ProjectRole;
    expires_at: string;
    accepted_at: string | null;
    created_at: string;
    updated_at: string;
}

export interface Label {
    id: number;
    project_id: number;
    name: string;
    color: ProjectColor;
    created_at: string;
    updated_at: string;
}

export interface Project {
    id: number;
    user_id: number;
    name: string;
    description: string | null;
    color: ProjectColor;
    tasks_count?: number;
    created_at: string;
    updated_at: string;
    user?: User | null;
    members?: ProjectMember[];
    invitations?: ProjectInvitation[];
    labels?: Label[];
}

export interface Subtask {
    id: number;
    task_id: number;
    title: string;
    completed: boolean;
    created_at: string;
    updated_at: string;
}

export interface Comment {
    id: number;
    task_id: number;
    user_id: number;
    body: string;
    created_at: string;
    updated_at: string;
    user?: User | null;
}

export interface Attachment {
    id: number;
    task_id: number;
    user_id: number;
    name: string;
    mime_type: string;
    size: number;
    created_at: string;
    updated_at: string;
}

export interface TimeEntry {
    id: number;
    task_id: number;
    user_id: number;
    started_at: string;
    ended_at: string | null;
    duration_seconds: number;
    note: string | null;
    created_at: string;
    updated_at: string;
    user?: User | null;
}

export interface TimeByProject {
    project_id: number | null;
    name: string;
    color: ProjectColor;
    total_seconds: number;
    entries_count: number;
}

export interface TimeByUser {
    user_id: number;
    name: string;
    total_seconds: number;
    entries_count: number;
}

export interface TimeSummary {
    total_seconds: number;
    entries_count: number;
    active_timers: number;
    by_project: TimeByProject[];
    by_user: TimeByUser[];
}

export interface Task {
    id: number;
    user_id: number;
    project_id: number | null;
    assignee_id: number | null;
    title: string;
    description: string | null;
    status: TaskStatus;
    priority: TaskPriority;
    due_date: string | null;
    recurrence_rule?: RecurrenceRule | null;
    recurrence_interval?: number;
    next_recurrence_at?: string | null;
    recurrence_parent_id?: number | null;
    created_at: string;
    updated_at: string;
    project?: Project | null;
    assignee?: User | null;
    labels?: Label[];
    subtasks?: Subtask[];
    comments?: Comment[];
    attachments?: Attachment[];
    time_entries?: TimeEntry[];
}

export interface TaskStats {
    total: number;
    todo: number;
    in_progress: number;
    done: number;
    high_priority: number;
}

export interface TaskFilters {
    search: string;
    status: string;
    priority: string;
    project_id: string;
    label_id: string;
    view: string;
}

export type NotificationKind =
    | 'task_overdue'
    | 'task_due_soon'
    | 'project_invited'
    | 'task_assigned'
    | 'export_ready'
    | 'sprint_rollover'
    | 'comment_mention';

export interface WorkspaceNotification {
    id: number;
    user_id: number;
    task_id: number | null;
    kind: NotificationKind;
    title: string;
    body: string;
    action_url: string | null;
    read_at: string | null;
    created_at: string;
    updated_at: string;
}

export interface SharedNotifications {
    unread_count: number;
    items: WorkspaceNotification[];
}

export interface ActivityLog {
    id: number;
    user_id: number;
    project_id: number | null;
    task_id: number | null;
    action: string;
    subject_type: string;
    subject_title: string;
    details: string | null;
    created_at: string;
    updated_at: string;
    user?: User | null;
    project?: Project | null;
}

export interface InsightsSummary {
    total_tasks: number;
    completed_tasks: number;
    completion_rate: number;
    in_progress_tasks: number;
    overdue_count: number;
    due_soon_count: number;
    high_priority_open: number;
    shared_projects_count: number;
    completed_last_7_days: number;
}

export interface ProjectBreakdown {
    id: number;
    name: string;
    color: ProjectColor;
    total: number;
    todo: number;
    in_progress: number;
    done: number;
    overdue: number;
    completion_rate: number;
    member_count: number;
    is_shared: boolean;
}

export interface AssigneeWorkload {
    user_id: number | null;
    name: string;
    total: number;
    todo: number;
    in_progress: number;
    done: number;
    high_priority: number;
}

export interface DailyTrendPoint {
    date: string;
    label: string;
    created: number;
    completed: number;
    activities: number;
}

export interface APIToken {
    id: number;
    name: string;
    token_prefix: string;
    abilities: string[];
    last_used_at: string | null;
    expires_at: string | null;
    created_at: string;
}

export interface WorkspaceExport {
    id: number;
    user_id: number;
    project_id: number | null;
    format: 'csv' | 'json';
    status: 'queued' | 'processing' | 'completed' | 'failed';
    workflow_run_id: string | null;
    file_name: string | null;
    task_count: number;
    error_message: string | null;
    completed_at: string | null;
    created_at: string;
    updated_at: string;
    project?: Project | null;
}

export interface WorkflowRunSummary {
    id: string;
    workflow: string;
    status: string;
    attributes?: Record<string, string>;
    wake_at?: string;
    created_at: string;
    finished_at?: string;
}

export interface TemplateTaskSpec {
    title: string;
    description?: string;
    priority?: string;
    subtasks?: string[];
}

export interface WorkspaceTemplate {
    id: number;
    kind: 'task' | 'project';
    name: string;
    description: string | null;
    color: ProjectColor;
    priority: TaskPriority;
    recurrence_rule: RecurrenceRule | null;
    subtasks: string[];
    tasks: TemplateTaskSpec[];
    created_at: string;
}

export interface ActiveSession {
    id: string;
    ip_address: string | null;
    user_agent: string | null;
    last_activity: string | null;
    is_current: boolean;
}

export interface FeatureFlagMeta {
    name: string;
    label: string;
    description: string;
}

export interface WebhookDelivery {
    id: number;
    webhook_id: number;
    event: string;
    status_code: number | null;
    success: boolean;
    duration_ms: number;
    response_body: string | null;
    error_message: string | null;
    created_at: string;
}

export interface Webhook {
    id: number;
    project_id: number;
    name: string;
    url: string;
    events: string[];
    active: boolean;
    created_at: string;
    updated_at: string;
    deliveries: WebhookDelivery[];
}

export type SharedProps = {
    name: string;
    status: unknown;
    notifications?: SharedNotifications | null;
    features?: Record<string, boolean>;
    workspaces?: Workspace[];
    current_workspace_id?: number | null;
    auth: {
        user: User | null;
    };
    [key: string]: unknown;
};
