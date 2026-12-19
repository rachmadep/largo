<script lang="ts">
    import { Link } from '@inertiajs/svelte';
    import AppLayout from '@/layouts/AppLayout.svelte';
    import { getProjectColorStyle } from '@/lib/projectColors';
    import type {
        ActivityLog,
        AssigneeWorkload,
        DailyTrendPoint,
        InsightsSummary,
        ProjectBreakdown,
        Task,
        TimeSummary,
    } from '@/types';

    interface Props {
        summary: InsightsSummary;
        project_breakdown: ProjectBreakdown[];
        assignee_workload: AssigneeWorkload[];
        daily_trend: DailyTrendPoint[];
        overdue_tasks: Task[];
        activities: ActivityLog[];
        time_summary?: TimeSummary;
    }

    let {
        summary,
        project_breakdown,
        assignee_workload,
        daily_trend,
        overdue_tasks,
        activities,
        time_summary = { total_seconds: 0, entries_count: 0, active_timers: 0, by_project: [], by_user: [] },
    }: Props = $props();

    function formatHours(secs: number): string {
        const h = Math.floor(secs / 3600);
        const m = Math.floor((secs % 3600) / 60);
        if (h > 0) return `${h}h ${m}m`;
        if (m > 0) return `${m}m`;
        return `${secs}s`;
    }

    const maxProjectTime = $derived(
        Math.max(1, ...time_summary.by_project.map((p) => p.total_seconds)),
    );
    const maxUserTime = $derived(
        Math.max(1, ...time_summary.by_user.map((u) => u.total_seconds)),
    );

    const maxTrendBar = $derived(
        Math.max(
            1,
            ...daily_trend.map((d) => Math.max(d.created, d.completed, d.activities)),
        ),
    );

    function actionMeta(action: string): { label: string; badgeClass: string } {
        switch (action) {
            case 'task.completed':
                return {
                    label: 'Completed',
                    badgeClass:
                        'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-900/60 dark:bg-emerald-950/50 dark:text-emerald-300',
                };
            case 'task.created':
                return {
                    label: 'Created Task',
                    badgeClass:
                        'border-indigo-200 bg-indigo-50 text-indigo-700 dark:border-indigo-900/60 dark:bg-indigo-950/50 dark:text-indigo-300',
                };
            case 'task.deleted':
            case 'project.deleted':
            case 'member.removed':
                return {
                    label: action === 'task.deleted' ? 'Deleted Task' : action === 'project.deleted' ? 'Deleted Project' : 'Removed Member',
                    badgeClass:
                        'border-rose-200 bg-rose-50 text-rose-700 dark:border-rose-900/60 dark:bg-rose-950/50 dark:text-rose-300',
                };
            case 'comment.created':
                return {
                    label: 'Commented',
                    badgeClass:
                        'border-sky-200 bg-sky-50 text-sky-700 dark:border-sky-900/60 dark:bg-sky-950/50 dark:text-sky-300',
                };
            case 'attachment.uploaded':
                return {
                    label: 'Uploaded File',
                    badgeClass:
                        'border-violet-200 bg-violet-50 text-violet-700 dark:border-violet-900/60 dark:bg-violet-950/50 dark:text-violet-300',
                };
            case 'member.invited':
            case 'member.updated':
            case 'member.left':
                return {
                    label:
                        action === 'member.invited'
                            ? 'Invited Member'
                            : action === 'member.left'
                              ? 'Left Project'
                              : 'Updated Role',
                    badgeClass:
                        'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-900/60 dark:bg-amber-950/50 dark:text-amber-300',
                };
            default:
                return {
                    label: action.replace('.', ' '),
                    badgeClass:
                        'border-zinc-200 bg-zinc-100 text-zinc-700 dark:border-zinc-700 dark:bg-zinc-800 dark:text-zinc-300',
                };
        }
    }

    function initialsFor(name?: string | null): string {
        return (name ?? 'U')
            .split(' ')
            .filter(Boolean)
            .slice(0, 2)
            .map((part) => part[0]?.toUpperCase() ?? '')
            .join('');
    }

    function formatRelativeTime(isoDate: string): string {
        const diffMs = Date.now() - new Date(isoDate).getTime();
        const mins = Math.max(0, Math.floor(diffMs / 60000));
        if (mins < 1) return 'Just now';
        if (mins < 60) return `${mins}m ago`;
        const hours = Math.floor(mins / 60);
        if (hours < 24) return `${hours}h ago`;
        const days = Math.floor(hours / 24);
        return `${days}d ago`;
    }

    function barHeightPct(value: number): number {
        if (value <= 0) return 0;
        return Math.max(10, Math.round((value / maxTrendBar) * 100));
    }
</script>

<AppLayout
    title="Insights"
    description="Real-time completion velocity, team workload, and workspace activity"
>
    {#snippet actions()}
        <Link
            href="/dashboard"
            class="rounded-lg border border-zinc-200 bg-white px-3 py-1.5 text-xs font-medium text-zinc-700 shadow-2xs transition hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800"
        >
            Open Board →
        </Link>
    {/snippet}

    <!-- KPI Cards -->
    <section class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div class="rounded-2xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#141413]">
            <p class="text-xs font-medium tracking-wide text-zinc-500 uppercase dark:text-zinc-400">
                Completion Rate
            </p>
            <p class="mt-2 text-3xl font-semibold tracking-tight text-indigo-600 tabular-nums dark:text-indigo-400">
                {summary.completion_rate}%
            </p>
            <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                {summary.completed_tasks} of {summary.total_tasks} tasks finished
            </p>
        </div>

        <div class="rounded-2xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#141413]">
            <p class="text-xs font-medium tracking-wide text-zinc-500 uppercase dark:text-zinc-400">
                Completed (7d)
            </p>
            <p class="mt-2 text-3xl font-semibold tracking-tight text-emerald-600 tabular-nums dark:text-emerald-400">
                {summary.completed_last_7_days}
            </p>
            <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                {summary.in_progress_tasks} currently in progress
            </p>
        </div>

        <div class="rounded-2xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#141413]">
            <p class="text-xs font-medium tracking-wide text-zinc-500 uppercase dark:text-zinc-400">
                Overdue Tasks
            </p>
            <p class="mt-2 text-3xl font-semibold tracking-tight text-rose-600 tabular-nums dark:text-rose-400">
                {summary.overdue_count}
            </p>
            <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                {summary.due_soon_count} due today or tomorrow
            </p>
        </div>

        <div class="rounded-2xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#141413]">
            <p class="text-xs font-medium tracking-wide text-zinc-500 uppercase dark:text-zinc-400">
                High Priority Open
            </p>
            <p class="mt-2 text-3xl font-semibold tracking-tight text-amber-600 tabular-nums dark:text-amber-400">
                {summary.high_priority_open}
            </p>
            <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                {summary.shared_projects_count} shared {summary.shared_projects_count === 1 ? 'project' : 'projects'} active
            </p>
        </div>
    </section>

    <!-- 7-Day Rhythm + Overdue Watchlist -->
    <section class="mt-6 grid gap-6 lg:grid-cols-12">
        <div class="rounded-2xl border border-zinc-200 bg-white p-5 lg:col-span-7 dark:border-zinc-800 dark:bg-[#141413]">
            <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
                <div>
                    <h2 class="text-base font-semibold tracking-tight">7-Day Workspace Rhythm</h2>
                    <p class="text-xs text-zinc-500 dark:text-zinc-400">
                        Daily task creations, completions, and activity events
                    </p>
                </div>
                <div class="flex items-center gap-3 text-[11px] text-zinc-500 dark:text-zinc-400">
                    <span class="inline-flex items-center gap-1.5">
                        <span class="h-2 w-2 rounded-full bg-indigo-500"></span>
                        Created
                    </span>
                    <span class="inline-flex items-center gap-1.5">
                        <span class="h-2 w-2 rounded-full bg-emerald-500"></span>
                        Completed
                    </span>
                    <span class="inline-flex items-center gap-1.5">
                        <span class="h-2 w-2 rounded-full bg-sky-400"></span>
                        Activity
                    </span>
                </div>
            </div>

            <div class="grid grid-cols-7 gap-2 pt-2">
                {#each daily_trend as day (day.date)}
                    <div class="flex flex-col items-center gap-2">
                        <div class="flex h-36 w-full items-end justify-center gap-1 rounded-xl bg-zinc-50/80 px-1.5 pt-3 pb-1.5 dark:bg-zinc-900/50">
                            <div
                                title={`${day.date}: ${day.created} created`}
                                class="w-2.5 rounded-t-sm bg-indigo-500 transition-all"
                                style={`height: ${barHeightPct(day.created)}%`}
                            ></div>
                            <div
                                title={`${day.date}: ${day.completed} completed`}
                                class="w-2.5 rounded-t-sm bg-emerald-500 transition-all"
                                style={`height: ${barHeightPct(day.completed)}%`}
                            ></div>
                            <div
                                title={`${day.date}: ${day.activities} activities`}
                                class="w-2.5 rounded-t-sm bg-sky-400 transition-all"
                                style={`height: ${barHeightPct(day.activities)}%`}
                            ></div>
                        </div>
                        <div class="text-center">
                            <p class="text-xs font-medium text-zinc-700 dark:text-zinc-300">{day.label}</p>
                            <p class="text-[10px] text-zinc-400 tabular-nums dark:text-zinc-500">
                                {day.created}/{day.completed}/{day.activities}
                            </p>
                        </div>
                    </div>
                {/each}
            </div>
        </div>

        <div class="rounded-2xl border border-zinc-200 bg-white p-5 lg:col-span-5 dark:border-zinc-800 dark:bg-[#141413]">
            <div class="mb-4 flex items-center justify-between gap-2">
                <div>
                    <h2 class="text-base font-semibold tracking-tight">Overdue Attention</h2>
                    <p class="text-xs text-zinc-500 dark:text-zinc-400">
                        Incomplete tasks past their due date
                    </p>
                </div>
                {#if overdue_tasks.length > 0}
                    <span class="rounded-full bg-rose-100 px-2.5 py-0.5 text-xs font-semibold text-rose-700 dark:bg-rose-950/60 dark:text-rose-300">
                        {overdue_tasks.length}
                    </span>
                {/if}
            </div>

            {#if overdue_tasks.length === 0}
                <div class="flex h-40 flex-col items-center justify-center rounded-xl border border-dashed border-zinc-200 text-center dark:border-zinc-800">
                    <p class="text-sm font-medium text-emerald-600 dark:text-emerald-400">No overdue tasks</p>
                    <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">Everything is on schedule.</p>
                </div>
            {:else}
                <div class="space-y-2.5">
                    {#each overdue_tasks as task (task.id)}
                        <Link
                            href={`/dashboard?task=${task.id}`}
                            class="flex items-center justify-between gap-3 rounded-xl border border-zinc-200/80 px-3.5 py-2.5 transition hover:border-rose-300 hover:bg-rose-50/40 dark:border-zinc-800 dark:hover:border-rose-900/60 dark:hover:bg-rose-950/20"
                        >
                            <div class="min-w-0">
                                <p class="truncate text-sm font-medium text-zinc-900 dark:text-zinc-100">
                                    {task.title}
                                </p>
                                <p class="mt-0.5 truncate text-xs text-zinc-500 dark:text-zinc-400">
                                    {task.project?.name ?? 'Uncategorized'}
                                    {#if task.assignee}
                                        · {task.assignee.name}
                                    {/if}
                                </p>
                            </div>
                            <span class="shrink-0 rounded-full bg-rose-50 px-2 py-0.5 text-[11px] font-medium text-rose-700 dark:bg-rose-950/50 dark:text-rose-300">
                                Due {task.due_date}
                            </span>
                        </Link>
                    {/each}
                </div>
            {/if}
        </div>
    </section>

    <!-- Project Breakdown & Team Workload -->
    <section class="mt-6 grid gap-6 lg:grid-cols-2">
        <div class="rounded-2xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#141413]">
            <div class="mb-4">
                <h2 class="text-base font-semibold tracking-tight">Project Breakdown</h2>
                <p class="text-xs text-zinc-500 dark:text-zinc-400">
                    Completion progress across active and shared spaces
                </p>
            </div>

            {#if project_breakdown.length === 0}
                <p class="py-8 text-center text-sm text-zinc-500 dark:text-zinc-400">
                    No tasks organized into projects yet.
                </p>
            {:else}
                <div class="space-y-4">
                    {#each project_breakdown as proj (proj.id)}
                        {@const style = getProjectColorStyle(proj.color)}
                        <div class="space-y-1.5">
                            <div class="flex items-center justify-between gap-2 text-sm">
                                <div class="flex min-w-0 items-center gap-2">
                                    <span class={`h-2.5 w-2.5 shrink-0 rounded-full ${style.dot}`}></span>
                                    {#if proj.id > 0}
                                        <Link
                                            href={`/dashboard?project_id=${proj.id}`}
                                            class="truncate font-medium text-zinc-900 hover:underline dark:text-zinc-100"
                                        >
                                            {proj.name}
                                        </Link>
                                    {:else}
                                        <Link
                                            href="/dashboard?project_id=none"
                                            class="truncate font-medium text-zinc-900 hover:underline dark:text-zinc-100"
                                        >
                                            {proj.name}
                                        </Link>
                                    {/if}
                                    {#if proj.is_shared}
                                        <span class="rounded-full bg-indigo-50 px-1.5 py-0.5 text-[10px] font-medium text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-300">
                                            {proj.member_count} members
                                        </span>
                                    {/if}
                                </div>
                                <span class="shrink-0 text-xs font-medium text-zinc-600 tabular-nums dark:text-zinc-400">
                                    {proj.done}/{proj.total} ({proj.completion_rate}%)
                                </span>
                            </div>
                            <div class="h-2 w-full overflow-hidden rounded-full bg-zinc-100 dark:bg-zinc-800">
                                <div
                                    class={`h-full rounded-full transition-all duration-300 ${style.bar}`}
                                    style={`width: ${proj.completion_rate}%`}
                                ></div>
                            </div>
                        </div>
                    {/each}
                </div>
            {/if}
        </div>

        <div class="rounded-2xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#141413]">
            <div class="mb-4">
                <h2 class="text-base font-semibold tracking-tight">Workload by Assignee</h2>
                <p class="text-xs text-zinc-500 dark:text-zinc-400">
                    Distribution across Done, In Progress, and To Do
                </p>
            </div>

            {#if assignee_workload.length === 0}
                <p class="py-8 text-center text-sm text-zinc-500 dark:text-zinc-400">
                    No tasks assigned yet.
                </p>
            {:else}
                <div class="space-y-4">
                    {#each assignee_workload as member (member.user_id ?? 0)}
                        {@const donePct = member.total > 0 ? Math.round((member.done / member.total) * 100) : 0}
                        {@const activePct = member.total > 0 ? Math.round((member.in_progress / member.total) * 100) : 0}
                        {@const todoPct = Math.max(0, 100 - donePct - activePct)}
                        <div class="space-y-1.5">
                            <div class="flex items-center justify-between gap-2 text-sm">
                                <div class="flex items-center gap-2">
                                    <span class="flex h-6 w-6 items-center justify-center rounded-full bg-zinc-200 text-[10px] font-semibold text-zinc-700 dark:bg-zinc-800 dark:text-zinc-200">
                                        {initialsFor(member.name)}
                                    </span>
                                    <span class="font-medium text-zinc-900 dark:text-zinc-100">{member.name}</span>
                                    {#if member.high_priority > 0}
                                        <span class="rounded-full bg-rose-50 px-1.5 py-0.5 text-[10px] font-medium text-rose-700 dark:bg-rose-950/50 dark:text-rose-300">
                                            {member.high_priority} urgent
                                        </span>
                                    {/if}
                                </div>
                                <span class="text-xs text-zinc-500 tabular-nums dark:text-zinc-400">
                                    {member.total} {member.total === 1 ? 'task' : 'tasks'}
                                </span>
                            </div>
                            <div class="flex h-2 w-full overflow-hidden rounded-full bg-zinc-100 dark:bg-zinc-800">
                                {#if donePct > 0}
                                    <div class="h-full bg-emerald-500" style={`width: ${donePct}%`} title={`Done: ${member.done}`}></div>
                                {/if}
                                {#if activePct > 0}
                                    <div class="h-full bg-blue-500" style={`width: ${activePct}%`} title={`In Progress: ${member.in_progress}`}></div>
                                {/if}
                                {#if todoPct > 0}
                                    <div class="h-full bg-zinc-300 dark:bg-zinc-600" style={`width: ${todoPct}%`} title={`To Do: ${member.todo}`}></div>
                                {/if}
                            </div>
                        </div>
                    {/each}
                </div>
            {/if}
        </div>
    </section>

    <!-- Live Activity Feed -->
    <section class="mt-6 rounded-2xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#141413]">
        <div class="mb-4 flex items-center justify-between gap-2">
            <div>
                <h2 class="text-base font-semibold tracking-tight">Recent Activity Feed</h2>
                <p class="text-xs text-zinc-500 dark:text-zinc-400">
                    Event-driven audit stream recorded automatically from workspace actions
                </p>
            </div>
            <span class="text-xs text-zinc-400 dark:text-zinc-500">{activities.length} recent events</span>
        </div>

        {#if activities.length === 0}
            <div class="rounded-xl border border-dashed border-zinc-200 py-10 text-center dark:border-zinc-800">
                <p class="text-sm font-medium text-zinc-700 dark:text-zinc-300">No activity recorded yet</p>
                <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                    Create, update, or comment on tasks to see events stream here.
                </p>
            </div>
        {:else}
            <div class="divide-y divide-zinc-100 dark:divide-zinc-800">
                {#each activities as entry (entry.id)}
                    {@const meta = actionMeta(entry.action)}
                    {@const projectStyle = entry.project ? getProjectColorStyle(entry.project.color) : null}
                    <div class="flex flex-col gap-2 py-3.5 sm:flex-row sm:items-center sm:justify-between">
                        <div class="flex min-w-0 items-start gap-3">
                            <span class="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-indigo-50 text-xs font-semibold text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-300">
                                {initialsFor(entry.user?.name)}
                            </span>
                            <div class="min-w-0">
                                <div class="flex flex-wrap items-center gap-2">
                                    <span class="text-sm font-medium text-zinc-900 dark:text-zinc-100">
                                        {entry.user?.name ?? 'Workspace Member'}
                                    </span>
                                    <span class={`rounded-full border px-2 py-0.5 text-[11px] font-medium ${meta.badgeClass}`}>
                                        {meta.label}
                                    </span>
                                    {#if entry.project && projectStyle}
                                        <span class={`inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-[11px] font-medium ${projectStyle.badge}`}>
                                            <span class={`h-1.5 w-1.5 rounded-full ${projectStyle.dot}`}></span>
                                            {entry.project.name}
                                        </span>
                                    {/if}
                                </div>
                                <p class="mt-1 text-sm text-zinc-800 dark:text-zinc-200">
                                    {#if entry.task_id}
                                        <Link
                                            href={`/dashboard?task=${entry.task_id}`}
                                            class="font-medium hover:underline"
                                        >
                                            {entry.subject_title}
                                        </Link>
                                    {:else}
                                        <span class="font-medium">{entry.subject_title}</span>
                                    {/if}
                                </p>
                                {#if entry.details}
                                    <p class="mt-0.5 text-xs text-zinc-500 dark:text-zinc-400">{entry.details}</p>
                                {/if}
                            </div>
                        </div>

                        <span class="shrink-0 pl-11 text-xs text-zinc-400 sm:pl-0 dark:text-zinc-500">
                            {formatRelativeTime(entry.created_at)}
                        </span>
                    </div>
                {/each}
            </div>
        {/if}
    </section>

    <!-- Time Tracking & Work Logs -->
    <section class="mt-6 rounded-2xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#141413]">
        <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
            <div>
                <h2 class="text-base font-semibold tracking-tight">Time Tracking &amp; Work Logs</h2>
                <p class="text-xs text-zinc-500 dark:text-zinc-400">
                    Logged hours across your accessible projects and team members.
                </p>
            </div>
            <div class="flex items-center gap-2">
                <span class="rounded-full border border-indigo-200 bg-indigo-50 px-2.5 py-1 font-mono text-xs font-semibold text-indigo-700 dark:border-indigo-500/30 dark:bg-indigo-500/15 dark:text-indigo-300">
                    {formatHours(time_summary.total_seconds)} total
                </span>
                {#if time_summary.active_timers > 0}
                    <span class="rounded-full border border-rose-200 bg-rose-50 px-2.5 py-1 text-xs font-medium text-rose-700 dark:border-rose-900/60 dark:bg-rose-950/50 dark:text-rose-300">
                        {time_summary.active_timers} running
                    </span>
                {/if}
            </div>
        </div>

        {#if time_summary.entries_count === 0}
            <p class="rounded-xl border border-dashed border-zinc-200 py-8 text-center text-xs text-zinc-500 dark:border-zinc-800">
                No completed time logs yet. Start a timer or log minutes inside any task drawer.
            </p>
        {:else}
            <div class="grid gap-6 md:grid-cols-2">
                <div>
                    <h3 class="mb-2 text-xs font-semibold tracking-wider text-zinc-400 uppercase">By Project</h3>
                    <div class="space-y-2.5">
                        {#each time_summary.by_project as bp (bp.name)}
                            {@const style = getProjectColorStyle(bp.color)}
                            <div>
                                <div class="mb-1 flex items-center justify-between text-xs">
                                    <span class="inline-flex items-center gap-1.5 font-medium text-zinc-800 dark:text-zinc-200">
                                        <span class={`h-2 w-2 rounded-full ${style.dot}`}></span>
                                        {bp.name}
                                    </span>
                                    <span class="font-mono text-zinc-500 tabular-nums">{formatHours(bp.total_seconds)}</span>
                                </div>
                                <div class="h-1.5 w-full overflow-hidden rounded-full bg-zinc-100 dark:bg-zinc-800">
                                    <div
                                        class="h-full rounded-full bg-indigo-500"
                                        style={`width: ${Math.max(4, Math.round((bp.total_seconds / maxProjectTime) * 100))}%`}
                                    ></div>
                                </div>
                            </div>
                        {/each}
                    </div>
                </div>

                <div>
                    <h3 class="mb-2 text-xs font-semibold tracking-wider text-zinc-400 uppercase">By Member</h3>
                    <div class="space-y-2.5">
                        {#each time_summary.by_user as bu (bu.user_id)}
                            <div>
                                <div class="mb-1 flex items-center justify-between text-xs">
                                    <span class="font-medium text-zinc-800 dark:text-zinc-200">{bu.name}</span>
                                    <span class="font-mono text-zinc-500 tabular-nums">{formatHours(bu.total_seconds)}</span>
                                </div>
                                <div class="h-1.5 w-full overflow-hidden rounded-full bg-zinc-100 dark:bg-zinc-800">
                                    <div
                                        class="h-full rounded-full bg-sky-500"
                                        style={`width: ${Math.max(4, Math.round((bu.total_seconds / maxUserTime) * 100))}%`}
                                    ></div>
                                </div>
                            </div>
                        {/each}
                    </div>
                </div>
            </div>
        {/if}
    </section>
</AppLayout>
