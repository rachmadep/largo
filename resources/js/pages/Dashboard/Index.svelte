<script lang="ts">
    import { Link, router, usePage } from '@inertiajs/svelte';
    import ProjectMembersModal from '@/components/ProjectMembersModal.svelte';
    import ProjectPresence from '@/components/ProjectPresence.svelte';
    import TaskCalendarView from '@/components/TaskCalendarView.svelte';
    import TaskDetailDrawer from '@/components/TaskDetailDrawer.svelte';
    import AppLayout from '@/layouts/AppLayout.svelte';
    import { getProjectColorStyle } from '@/lib/projectColors';
    import type { Label, Project, SharedProps, Task, TaskFilters, TaskPriority, TaskStats, TaskStatus, User } from '@/types';

    interface Props {
        tasks: Task[];
        stats: TaskStats;
        filters: TaskFilters;
        projects: Project[];
    }

    let { tasks, stats, filters, projects }: Props = $props();
    const page = usePage<SharedProps>();
    const user = $derived(page.props.auth?.user ?? null);
    const features = $derived(page.props.features ?? {});
    const calendarEnabled = $derived(features.calendar_view !== false);
    const bulkActionsEnabled = $derived(features.bulk_actions !== false);

    let search = $state('');
    let statusFilter = $state('');
    let priorityFilter = $state('');
    let projectFilter = $state('');
    let labelFilter = $state('');

    let pendingStatuses = $state<Record<number, TaskStatus>>({});
    let activeDragTaskId: number | null = null;
    let draggedTaskId = $state<number | null>(null);
    let dragOverStatus = $state<TaskStatus | null>(null);

    let selectedTaskIds = $state<number[]>([]);
    let bulkBusy = $state(false);

    let modalOpen = $state(false);
    let editingTask = $state<Task | null>(null);
    let modalDefaultStatus = $state<TaskStatus>('todo');
    let modalTitle = $state('');
    let modalDescription = $state('');
    let modalStatus = $state<TaskStatus>('todo');
    let modalPriority = $state<TaskPriority>('medium');
    let modalDueDate = $state('');
    let modalRecurrenceRule = $state('');
    let modalRecurrenceInterval = $state('1');
    let modalProjectId = $state('');
    let modalAssigneeId = $state('');
    let modalLabelIds = $state<number[]>([]);
    let modalSaving = $state(false);
    let modalErrors = $state<Record<string, string>>({});
    let membersModalProjectId = $state<number | null>(null);
    let selectedTaskId = $state<number | null>(null);
    let deletingId = $state<number | null>(null);

    $effect(() => {
        search = filters.search ?? '';
        statusFilter = filters.status ?? '';
        priorityFilter = filters.priority ?? '';
        projectFilter = filters.project_id ?? '';
        labelFilter = filters.label_id ?? '';
    });

    $effect(() => {
        const handleNewTask = () => {
            openCreateModal('todo');
        };
        window.addEventListener('largo:new-task', handleNewTask);
        return () => window.removeEventListener('largo:new-task', handleNewTask);
    });

    $effect(() => {
        if (typeof window === 'undefined') {
            return;
        }
        const current = new URL(page.url, window.location.origin);
        const taskParam = current.searchParams.get('task');
        const createParam = current.searchParams.get('create');

        let changed = false;
        if (taskParam) {
            const parsedId = Number(taskParam);
            if (Number.isInteger(parsedId) && parsedId > 0 && tasks.some((t) => t.id === parsedId)) {
                selectedTaskId = parsedId;
            }
            current.searchParams.delete('task');
            changed = true;
        }

        if (createParam === '1') {
            openCreateModal('todo');
            current.searchParams.delete('create');
            changed = true;
        }

        if (changed) {
            const nextUrl = current.pathname + (current.searchParams.toString() ? `?${current.searchParams.toString()}` : '');
            window.history.replaceState(window.history.state, '', nextUrl);
        }
    });

    const displayedTasks = $derived(
        tasks.map((task) => {
            const pending = pendingStatuses[task.id];
            return pending ? { ...task, status: pending } : task;
        }),
    );

    const selectedTask = $derived(
        selectedTaskId ? (displayedTasks.find((t) => t.id === selectedTaskId) ?? null) : null,
    );

    const displayedStats = $derived.by(() => {
        const next: TaskStats = { ...stats };
        for (const task of tasks) {
            const pending = pendingStatuses[task.id];
            if (!pending || pending === task.status) continue;

            if (task.status === 'todo') next.todo = Math.max(0, next.todo - 1);
            if (task.status === 'in_progress') next.in_progress = Math.max(0, next.in_progress - 1);
            if (task.status === 'done') next.done = Math.max(0, next.done - 1);

            if (pending === 'todo') next.todo += 1;
            if (pending === 'in_progress') next.in_progress += 1;
            if (pending === 'done') next.done += 1;

            if (task.priority === 'high') {
                if (task.status !== 'done' && pending === 'done') {
                    next.high_priority = Math.max(0, next.high_priority - 1);
                } else if (task.status === 'done' && pending !== 'done') {
                    next.high_priority += 1;
                }
            }
        }
        return next;
    });

    const viewMode = $derived<'board' | 'list' | 'calendar'>(
        filters.view === 'list'
            ? 'list'
            : filters.view === 'calendar' && calendarEnabled
              ? 'calendar'
              : 'board',
    );

    const KANBAN_COLUMNS: { status: TaskStatus; label: string; dotClass: string }[] = [
        { status: 'todo', label: 'To Do', dotClass: 'bg-zinc-400' },
        { status: 'in_progress', label: 'In Progress', dotClass: 'bg-blue-500' },
        { status: 'done', label: 'Done', dotClass: 'bg-emerald-500' },
    ];

    const STATUS_LABELS: Record<TaskStatus, string> = {
        todo: 'To Do',
        in_progress: 'In Progress',
        done: 'Done',
    };

    const STATUS_STYLES: Record<TaskStatus, string> = {
        todo: 'border-zinc-200 bg-zinc-100 text-zinc-700 dark:border-zinc-700 dark:bg-zinc-800 dark:text-zinc-300',
        in_progress:
            'border-blue-200 bg-blue-50 text-blue-700 dark:border-blue-900/60 dark:bg-blue-950/50 dark:text-blue-300',
        done: 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-900/60 dark:bg-emerald-950/50 dark:text-emerald-300',
    };

    const PRIORITY_LABELS: Record<TaskPriority, string> = {
        low: 'Low',
        medium: 'Medium',
        high: 'High',
    };

    const PRIORITY_STYLES: Record<TaskPriority, string> = {
        low: 'border-zinc-200 bg-zinc-50 text-zinc-600 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-400',
        medium:
            'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-900/60 dark:bg-amber-950/50 dark:text-amber-300',
        high: 'border-rose-200 bg-rose-50 text-rose-700 dark:border-rose-900/60 dark:bg-rose-950/50 dark:text-rose-300',
    };

    const completionRate = $derived(
        displayedStats.total > 0 ? Math.round((displayedStats.done / displayedStats.total) * 100) : 0,
    );
    const hasActiveFilters = $derived(
        Boolean(filters.search || filters.status || filters.priority || filters.project_id || filters.label_id),
    );

    const activeProject = $derived(
        filters.project_id && filters.project_id !== 'none'
            ? projects.find((p) => String(p.id) === filters.project_id) ?? null
            : null,
    );

    const membersModalProject = $derived(
        membersModalProjectId ? (projects.find((p) => p.id === membersModalProjectId) ?? null) : null,
    );

    const modalDefaultProjectId = $derived(
        editingTask
            ? editingTask.project_id
                ? String(editingTask.project_id)
                : ''
            : filters.project_id && filters.project_id !== 'none'
              ? filters.project_id
              : '',
    );

    const modalAssignees = $derived.by(() => {
        const list: User[] = [];
        const seen = new Set<number>();
        const pushUser = (candidate?: User | null) => {
            if (candidate && !seen.has(candidate.id)) {
                seen.add(candidate.id);
                list.push(candidate);
            }
        };

        const project = modalProjectId ? projects.find((p) => String(p.id) === modalProjectId) : null;
        if (project) {
            pushUser(project.user);
            for (const member of project.members ?? []) {
                pushUser(member.user);
            }
        } else {
            pushUser(user);
        }
        return list;
    });

    const modalLabels = $derived.by<Label[]>(() => {
        const project = modalProjectId ? projects.find((p) => String(p.id) === modalProjectId) : null;
        return project?.labels ?? [];
    });

    const allAvailableLabels = $derived.by<Label[]>(() => {
        if (activeProject) {
            return activeProject.labels ?? [];
        }
        const list: Label[] = [];
        for (const p of projects) {
            for (const lbl of p.labels ?? []) {
                list.push(lbl);
            }
        }
        return list;
    });

    function toggleTaskSelection(taskId: number) {
        if (selectedTaskIds.includes(taskId)) {
            selectedTaskIds = selectedTaskIds.filter((id) => id !== taskId);
        } else {
            selectedTaskIds = [...selectedTaskIds, taskId];
        }
    }

    function runBulkAction(action: 'status' | 'priority' | 'delete', value?: string) {
        if (selectedTaskIds.length === 0) return;
        if (action === 'delete' && !window.confirm(`Delete ${selectedTaskIds.length} selected tasks permanently?`)) {
            return;
        }
        bulkBusy = true;
        const payload: {
            task_ids: number[];
            action: 'status' | 'priority' | 'delete';
            status?: string;
            priority?: string;
        } = {
            task_ids: selectedTaskIds,
            action,
        };
        if (action === 'status' && value) payload.status = value;
        if (action === 'priority' && value) payload.priority = value;

        router.post('/tasks/bulk', payload, {
            preserveScroll: true,
            onSuccess: () => {
                selectedTaskIds = [];
            },
            onFinish: () => {
                bulkBusy = false;
            },
        });
    }

    function toggleModalLabel(labelId: number) {
        if (modalLabelIds.includes(labelId)) {
            modalLabelIds = modalLabelIds.filter((id) => id !== labelId);
        } else {
            modalLabelIds = [...modalLabelIds, labelId];
        }
    }

    function submitTaskForm(event: SubmitEvent) {
        event.preventDefault();
        modalSaving = true;
        modalErrors = {};

        const payload = {
            project_id: modalProjectId ? Number(modalProjectId) : null,
            assignee_id: modalAssigneeId ? Number(modalAssigneeId) : null,
            title: modalTitle,
            description: modalDescription.trim() === '' ? null : modalDescription,
            status: modalStatus,
            priority: modalPriority,
            due_date: modalDueDate || null,
            recurrence_rule: modalRecurrenceRule || null,
            recurrence_interval: modalRecurrenceRule ? Math.max(1, Number(modalRecurrenceInterval) || 1) : 1,
            label_ids: modalProjectId ? modalLabelIds : [],
        };

        const options = {
            preserveScroll: true,
            onSuccess: () => {
                closeModal();
            },
            onError: (errs: Record<string, string>) => {
                modalErrors = errs;
            },
            onFinish: () => {
                modalSaving = false;
            },
        };

        if (editingTask) {
            router.patch(`/tasks/${editingTask.id}`, payload, options);
        } else {
            router.post('/tasks', payload, options);
        }
    }

    function userInitials(name?: string | null): string {
        return (name ?? 'U')
            .split(' ')
            .filter(Boolean)
            .slice(0, 2)
            .map((part) => part[0]?.toUpperCase() ?? '')
            .join('');
    }

    function tasksForColumn(status: TaskStatus): Task[] {
        return displayedTasks.filter((task) => task.status === status);
    }

    function applyFilters(next: {
        search?: string;
        status?: string;
        priority?: string;
        project_id?: string;
        label_id?: string;
        view?: string;
    } = {}) {
        const params: Record<string, string> = {};
        const q = (next.search ?? search).trim();
        const st = next.status ?? statusFilter;
        const pr = next.priority ?? priorityFilter;
        const pj = next.project_id ?? projectFilter;
        const lb = next.label_id ?? labelFilter;
        const vw = next.view ?? viewMode;

        if (q) params.search = q;
        if (st) params.status = st;
        if (pr) params.priority = pr;
        if (pj) params.project_id = pj;
        if (lb) params.label_id = lb;
        if (vw === 'list' || vw === 'calendar') params.view = vw;

        router.get('/dashboard', params, {
            preserveState: true,
            preserveScroll: true,
            replace: true,
        });
    }

    function resetFilters() {
        search = '';
        statusFilter = '';
        priorityFilter = '';
        projectFilter = '';
        labelFilter = '';
        const params: Record<string, string> = viewMode !== 'board' ? { view: viewMode } : {};
        router.get('/dashboard', params, { preserveState: true, preserveScroll: true, replace: true });
    }

    function openCreateModal(defaultStatus: TaskStatus = 'todo', defaultDueDate = '') {
        editingTask = null;
        modalDefaultStatus = defaultStatus;
        modalTitle = '';
        modalDescription = '';
        modalStatus = defaultStatus;
        modalPriority = 'medium';
        modalDueDate = defaultDueDate;
        modalRecurrenceRule = '';
        modalRecurrenceInterval = '1';
        modalProjectId = filters.project_id && filters.project_id !== 'none' ? filters.project_id : '';
        modalAssigneeId = '';
        modalLabelIds = [];
        modalErrors = {};
        modalOpen = true;
    }

    function openEditModal(task: Task) {
        editingTask = task;
        modalDefaultStatus = task.status;
        modalTitle = task.title;
        modalDescription = task.description ?? '';
        modalStatus = task.status;
        modalPriority = task.priority;
        modalDueDate = task.due_date ?? '';
        modalRecurrenceRule = task.recurrence_rule ?? '';
        modalRecurrenceInterval = String(task.recurrence_interval ?? 1);
        modalProjectId = task.project_id ? String(task.project_id) : '';
        modalAssigneeId = task.assignee_id ? String(task.assignee_id) : '';
        modalLabelIds = (task.labels ?? []).map((l) => l.id);
        modalErrors = {};
        modalOpen = true;
    }

    function closeModal() {
        modalOpen = false;
        editingTask = null;
    }

    function moveTaskToStatus(task: Task, nextStatus: TaskStatus) {
        if (task.status === nextStatus) {
            return;
        }
        pendingStatuses = { ...pendingStatuses, [task.id]: nextStatus };
        router.patch(
            `/tasks/${task.id}`,
            { status: nextStatus },
            {
                preserveScroll: true,
                preserveState: true,
                async: true,
                onFinish: () => {
                    if (pendingStatuses[task.id] === nextStatus) {
                        const rest = { ...pendingStatuses };
                        delete rest[task.id];
                        pendingStatuses = rest;
                    }
                },
            },
        );
    }

    function handleDragStart(e: DragEvent, task: Task) {
        if (e.target instanceof HTMLElement && e.target.closest('button, select, option, input, textarea, a')) {
            e.preventDefault();
            return;
        }
        activeDragTaskId = task.id;
        if (e.dataTransfer) {
            e.dataTransfer.effectAllowed = 'move';
            e.dataTransfer.setData('application/x-task-id', String(task.id));
            e.dataTransfer.setData('text/plain', String(task.id));
        }
        requestAnimationFrame(() => {
            if (activeDragTaskId === task.id) {
                draggedTaskId = task.id;
            }
        });
    }

    function handleDragEnd() {
        activeDragTaskId = null;
        draggedTaskId = null;
        dragOverStatus = null;
    }

    function handleColumnDragEnter(e: DragEvent, status: TaskStatus) {
        e.preventDefault();
        dragOverStatus = status;
    }

    function handleColumnDragOver(e: DragEvent, status: TaskStatus) {
        e.preventDefault();
        if (e.dataTransfer) {
            e.dataTransfer.dropEffect = 'move';
        }
        if (dragOverStatus !== status) {
            dragOverStatus = status;
        }
    }

    function handleColumnDragLeave(e: DragEvent, status: TaskStatus) {
        const related = e.relatedTarget as Node | null;
        if (related && e.currentTarget instanceof Node && e.currentTarget.contains(related)) {
            return;
        }
        if (dragOverStatus === status) {
            dragOverStatus = null;
        }
    }

    function handleColumnDrop(e: DragEvent, targetStatus: TaskStatus) {
        e.preventDefault();
        const rawId = e.dataTransfer?.getData('application/x-task-id') || e.dataTransfer?.getData('text/plain');
        const parsed = rawId ? Number.parseInt(rawId, 10) : Number.NaN;
        const id = Number.isFinite(parsed) && parsed > 0 ? parsed : (activeDragTaskId ?? draggedTaskId);
        activeDragTaskId = null;
        dragOverStatus = null;
        draggedTaskId = null;

        if (!id) {
            return;
        }
        const task = displayedTasks.find((item) => item.id === id);
        if (!task) {
            return;
        }
        moveTaskToStatus(task, targetStatus);
    }

    function handleDelete(task: Task) {
        if (!window.confirm(`Delete "${task.title}"? This action cannot be undone.`)) {
            return;
        }
        deletingId = task.id;
        router.delete(`/tasks/${task.id}`, {
            preserveScroll: true,
            onSuccess: () => {
                if (selectedTaskId === task.id) {
                    selectedTaskId = null;
                }
            },
            onFinish: () => {
                deletingId = null;
            },
        });
    }
</script>

<AppLayout
    title={activeProject ? activeProject.name : filters.project_id === 'none' ? 'Uncategorized Tasks' : 'Dashboard'}
    description={activeProject?.description ?? (user ? `Welcome back, ${user.name}` : 'Calm momentum for real-time work.')}
>
    {#snippet actions()}
        {#if activeProject}
            <ProjectPresence projectId={activeProject.id} />
            <button
                type="button"
                onclick={() => (membersModalProjectId = activeProject.id)}
                class="hidden items-center gap-1.5 rounded-lg border border-zinc-200 bg-white px-2.5 py-1.5 text-xs font-medium text-zinc-700 shadow-2xs transition hover:bg-zinc-50 sm:inline-flex dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800"
            >
                Members ({1 + (activeProject.members?.length ?? 0)})
            </button>
        {/if}

        <div class="inline-flex rounded-lg border border-zinc-200 bg-zinc-100 p-0.5 dark:border-zinc-700 dark:bg-zinc-900">
            <button
                type="button"
                onclick={() => {
                    statusFilter = '';
                    applyFilters({ view: 'board', status: '' });
                }}
                class={`rounded-md px-2.5 py-1 text-xs font-medium transition ${
                    viewMode === 'board'
                        ? 'bg-white text-zinc-900 shadow-2xs dark:bg-zinc-800 dark:text-zinc-100'
                        : 'text-zinc-600 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-zinc-100'
                }`}
            >
                Board
            </button>
            <button
                type="button"
                onclick={() => applyFilters({ view: 'list' })}
                class={`rounded-md px-2.5 py-1 text-xs font-medium transition ${
                    viewMode === 'list'
                        ? 'bg-white text-zinc-900 shadow-2xs dark:bg-zinc-800 dark:text-zinc-100'
                        : 'text-zinc-600 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-zinc-100'
                }`}
            >
                List
            </button>
            {#if calendarEnabled}
                <button
                    type="button"
                    onclick={() => {
                        statusFilter = '';
                        applyFilters({ view: 'calendar', status: '' });
                    }}
                    class={`rounded-md px-2.5 py-1 text-xs font-medium transition ${
                        viewMode === 'calendar'
                            ? 'bg-white text-zinc-900 shadow-2xs dark:bg-zinc-800 dark:text-zinc-100'
                            : 'text-zinc-600 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-zinc-100'
                    }`}
                >
                    Calendar
                </button>
            {/if}
        </div>

        <button
            type="button"
            onclick={() => openCreateModal('todo')}
            class="inline-flex items-center gap-1.5 rounded-lg bg-zinc-900 px-3.5 py-2 text-sm font-medium text-white shadow-xs transition hover:bg-zinc-800 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-white"
        >
            <svg class="h-4 w-4" viewBox="0 0 20 20" fill="currentColor">
                <path d="M10.75 4.75a.75.75 0 0 0-1.5 0v4.5h-4.5a.75.75 0 0 0 0 1.5h4.5v4.5a.75.75 0 0 0 1.5 0v-4.5h4.5a.75.75 0 0 0 0-1.5h-4.5v-4.5Z" />
            </svg>
            <span>New Task</span>
        </button>
    {/snippet}

    <!-- KPI Summary Cards -->
    <section class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div class="rounded-2xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#141413]">
            <p class="text-xs font-medium tracking-wide text-zinc-500 uppercase dark:text-zinc-400">Total Tasks</p>
            <p class="mt-2 text-3xl font-semibold tracking-tight text-zinc-900 tabular-nums dark:text-zinc-100">
                {displayedStats.total}
            </p>
            <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">{displayedStats.todo} waiting in To Do</p>
        </div>

        <div class="rounded-2xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#141413]">
            <p class="text-xs font-medium tracking-wide text-zinc-500 uppercase dark:text-zinc-400">In Progress</p>
            <p class="mt-2 text-3xl font-semibold tracking-tight text-blue-600 tabular-nums dark:text-blue-400">
                {displayedStats.in_progress}
            </p>
            <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">Currently active</p>
        </div>

        <div class="rounded-2xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#141413]">
            <p class="text-xs font-medium tracking-wide text-zinc-500 uppercase dark:text-zinc-400">Completed</p>
            <p class="mt-2 text-3xl font-semibold tracking-tight text-emerald-600 tabular-nums dark:text-emerald-400">
                {displayedStats.done}
            </p>
            <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">{completionRate}% completion rate</p>
        </div>

        <div class="rounded-2xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#141413]">
            <p class="text-xs font-medium tracking-wide text-zinc-500 uppercase dark:text-zinc-400">High Priority Open</p>
            <p class="mt-2 text-3xl font-semibold tracking-tight text-rose-600 tabular-nums dark:text-rose-400">
                {displayedStats.high_priority}
            </p>
            <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">Urgent unfinished tasks</p>
        </div>
    </section>

    <!-- Progress Bar -->
    <section class="mt-5 rounded-2xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#141413]">
        <div class="mb-2 flex items-center justify-between text-sm">
            <span class="font-medium text-zinc-700 dark:text-zinc-300">
                {activeProject ? `${activeProject.name} Progress` : 'Workspace Progress'}
            </span>
            <span class="font-semibold text-zinc-900 tabular-nums dark:text-zinc-100">
                {displayedStats.done} / {displayedStats.total} done ({completionRate}%)
            </span>
        </div>
        <div class="h-2.5 w-full overflow-hidden rounded-full bg-zinc-100 dark:bg-zinc-800">
            <div
                class="h-full rounded-full bg-emerald-500 transition-all duration-300"
                style={`width: ${completionRate}%`}
            ></div>
        </div>
    </section>

    <!-- Project Filter Pills -->
    <section class="mt-5 flex flex-wrap items-center gap-2">
        <button
            type="button"
            onclick={() => {
                projectFilter = '';
                applyFilters({ project_id: '' });
            }}
            class={`inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs font-medium transition ${
                projectFilter === ''
                    ? 'border-zinc-900 bg-zinc-900 text-white dark:border-zinc-100 dark:bg-zinc-100 dark:text-zinc-900'
                    : 'border-zinc-200 bg-white text-zinc-700 hover:bg-zinc-50 dark:border-zinc-800 dark:bg-[#141413] dark:text-zinc-300 dark:hover:bg-zinc-800'
            }`}
        >
            <span>All Projects</span>
        </button>

        {#each projects as project (project.id)}
            {@const style = getProjectColorStyle(project.color)}
            {@const isSelected = projectFilter === String(project.id)}
            <button
                type="button"
                onclick={() => {
                    const nextId = String(project.id);
                    projectFilter = nextId;
                    applyFilters({ project_id: nextId });
                }}
                class={`inline-flex items-center gap-2 rounded-full border px-3 py-1.5 text-xs font-medium transition ${
                    isSelected
                        ? 'border-zinc-900 bg-zinc-900 text-white dark:border-zinc-100 dark:bg-zinc-100 dark:text-zinc-900'
                        : 'border-zinc-200 bg-white text-zinc-700 hover:bg-zinc-50 dark:border-zinc-800 dark:bg-[#141413] dark:text-zinc-300 dark:hover:bg-zinc-800'
                }`}
            >
                <span class={`h-2 w-2 rounded-full ${style.dot}`}></span>
                <span>{project.name}</span>
                {#if project.tasks_count !== undefined}
                    <span class={isSelected ? 'text-white/75 dark:text-zinc-600' : 'text-zinc-400 dark:text-zinc-500'}>
                        {project.tasks_count}
                    </span>
                {/if}
            </button>
        {/each}

        <button
            type="button"
            onclick={() => {
                projectFilter = 'none';
                applyFilters({ project_id: 'none' });
            }}
            class={`inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs font-medium transition ${
                projectFilter === 'none'
                    ? 'border-zinc-900 bg-zinc-900 text-white dark:border-zinc-100 dark:bg-zinc-100 dark:text-zinc-900'
                    : 'border-zinc-200 bg-white text-zinc-700 hover:bg-zinc-50 dark:border-zinc-800 dark:bg-[#141413] dark:text-zinc-300 dark:hover:bg-zinc-800'
            }`}
        >
            <span>Uncategorized</span>
        </button>

        <Link
            href="/projects"
            class="inline-flex items-center gap-1 rounded-full border border-dashed border-zinc-300 px-3 py-1.5 text-xs font-medium text-zinc-600 transition hover:border-zinc-400 hover:text-zinc-900 dark:border-zinc-700 dark:text-zinc-400 dark:hover:border-zinc-500 dark:hover:text-zinc-100"
        >
            <span>+ Manage Projects</span>
        </Link>
    </section>

    <!-- Filter Toolbar -->
    <section class="mt-4 rounded-2xl border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#141413]">
        <form
            onsubmit={(e) => {
                e.preventDefault();
                applyFilters({ search });
            }}
            class="flex flex-col gap-3 md:flex-row md:items-center"
        >
            <div class="relative flex-1">
                <svg
                    class="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-zinc-400"
                    viewBox="0 0 20 20"
                    fill="currentColor"
                >
                    <path
                        fill-rule="evenodd"
                        d="M9 3.5a5.5 5.5 0 1 0 0 11 5.5 5.5 0 0 0 0-11ZM2 9a7 7 0 1 1 12.452 4.391l3.328 3.329a.75.75 0 1 1-1.06 1.06l-3.329-3.328A7 7 0 0 1 2 9Z"
                        clip-rule="evenodd"
                    />
                </svg>
                <input
                    type="search"
                    bind:value={search}
                    placeholder="Search tasks by title or description..."
                    class="w-full rounded-lg border border-zinc-300 bg-white py-2 pr-3 pl-9 text-sm text-zinc-900 focus:border-zinc-900 focus:ring-2 focus:ring-zinc-900/10 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100 dark:focus:border-zinc-400"
                />
            </div>

            <div class="flex flex-wrap items-center gap-2">
                {#if viewMode === 'list'}
                    <select
                        aria-label="Filter by status"
                        bind:value={statusFilter}
                        onchange={(e) => applyFilters({ status: e.currentTarget.value })}
                        class="rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-700 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200"
                    >
                        <option value="">All Statuses</option>
                        <option value="todo">To Do</option>
                        <option value="in_progress">In Progress</option>
                        <option value="done">Done</option>
                    </select>
                {/if}

                <select
                    aria-label="Filter by priority"
                    bind:value={priorityFilter}
                    onchange={(e) => applyFilters({ priority: e.currentTarget.value })}
                    class="rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-700 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200"
                >
                    <option value="">All Priorities</option>
                    <option value="high">High</option>
                    <option value="medium">Medium</option>
                    <option value="low">Low</option>
                </select>

                {#if allAvailableLabels.length > 0}
                    <select
                        aria-label="Filter by label"
                        bind:value={labelFilter}
                        onchange={(e) => applyFilters({ label_id: e.currentTarget.value })}
                        class="rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-700 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200"
                    >
                        <option value="">All Labels</option>
                        {#each allAvailableLabels as lbl (lbl.id)}
                            <option value={String(lbl.id)}>{lbl.name}</option>
                        {/each}
                    </select>
                {/if}

                <button
                    type="submit"
                    class="rounded-lg border border-zinc-300 bg-zinc-50 px-3.5 py-2 text-sm font-medium text-zinc-800 transition hover:bg-zinc-100 dark:border-zinc-700 dark:bg-zinc-800 dark:text-zinc-200 dark:hover:bg-zinc-700"
                >
                    Search
                </button>

                {#if hasActiveFilters}
                    <button
                        type="button"
                        onclick={resetFilters}
                        class="rounded-lg px-3 py-2 text-sm font-medium text-zinc-500 transition hover:bg-zinc-100 hover:text-zinc-900 dark:text-zinc-400 dark:hover:bg-zinc-800 dark:hover:text-zinc-100"
                    >
                        Reset
                    </button>
                {/if}
            </div>
        </form>
    </section>

    {#if viewMode === 'board'}
        {#if filters.status}
            <div class="mt-4 flex items-center justify-between gap-3 rounded-xl border border-amber-200 bg-amber-50 px-4 py-2.5 text-xs text-amber-900 dark:border-amber-900/60 dark:bg-amber-950/40 dark:text-amber-200">
                <span>
                    Board is filtered to status <strong>{STATUS_LABELS[filters.status as TaskStatus] ?? filters.status}</strong>. Clear status filter to see all columns.
                </span>
                <button
                    type="button"
                    onclick={() => {
                        statusFilter = '';
                        applyFilters({ status: '' });
                    }}
                    class="rounded-md border border-amber-300 bg-white px-2.5 py-1 font-medium text-amber-900 hover:bg-amber-100 dark:border-amber-800 dark:bg-zinc-900 dark:text-amber-200"
                >
                    Show all columns
                </button>
            </div>
        {/if}

        <!-- Kanban Board View -->
        <section class="mt-5 grid gap-4 lg:grid-cols-3">
            {#each KANBAN_COLUMNS as column (column.status)}
                {@const columnTasks = tasksForColumn(column.status)}
                {@const isDropActive = dragOverStatus === column.status}
                <div
                    role="region"
                    aria-label={`${column.label} column`}
                    ondragenter={(e) => handleColumnDragEnter(e, column.status)}
                    ondragover={(e) => handleColumnDragOver(e, column.status)}
                    ondragleave={(e) => handleColumnDragLeave(e, column.status)}
                    ondrop={(e) => handleColumnDrop(e, column.status)}
                    class={`flex min-h-[26rem] flex-col rounded-2xl border p-3.5 transition ${
                        isDropActive
                            ? 'border-zinc-900 bg-zinc-100/90 ring-2 ring-zinc-900/15 dark:border-zinc-200 dark:bg-zinc-900 dark:ring-zinc-200/20'
                            : 'border-zinc-200 bg-zinc-100/70 dark:border-zinc-800 dark:bg-[#111110]'
                    }`}
                >
                    <div class="mb-3 flex items-center justify-between px-1">
                        <div class="flex items-center gap-2">
                            <span class={`h-2.5 w-2.5 rounded-full ${column.dotClass}`}></span>
                            <h2 class="text-sm font-semibold tracking-tight text-zinc-900 dark:text-zinc-100">
                                {column.label}
                            </h2>
                            <span class="rounded-full bg-zinc-200/80 px-2 py-0.5 text-xs font-medium text-zinc-700 tabular-nums dark:bg-zinc-800 dark:text-zinc-300">
                                {columnTasks.length}
                            </span>
                        </div>
                        <button
                            type="button"
                            onclick={() => openCreateModal(column.status)}
                            aria-label={`Add task to ${column.label}`}
                            title={`Add task to ${column.label}`}
                            class="rounded-md p-1 text-zinc-500 transition hover:bg-zinc-200/70 hover:text-zinc-900 dark:text-zinc-400 dark:hover:bg-zinc-800 dark:hover:text-zinc-100"
                        >
                            <svg class="h-4 w-4" viewBox="0 0 20 20" fill="currentColor">
                                <path d="M10.75 4.75a.75.75 0 0 0-1.5 0v4.5h-4.5a.75.75 0 0 0 0 1.5h4.5v4.5a.75.75 0 0 0 1.5 0v-4.5h4.5a.75.75 0 0 0 0-1.5h-4.5v-4.5Z" />
                            </svg>
                        </button>
                    </div>

                    <div class="flex flex-1 flex-col gap-3">
                        {#if columnTasks.length === 0}
                            <div class="flex flex-1 items-center justify-center rounded-xl border border-dashed border-zinc-300/90 p-6 text-center dark:border-zinc-800">
                                <p class="text-xs text-zinc-500 dark:text-zinc-500">
                                    Drop a task here or click + to add
                                </p>
                            </div>
                        {:else}
                            {#each columnTasks as task (task.id)}
                                {@const projectStyle = task.project ? getProjectColorStyle(task.project.color) : null}
                                {@const isSelected = selectedTaskIds.includes(task.id)}
                                <article
                                    draggable={true}
                                    ondragstart={(e) => handleDragStart(e, task)}
                                    ondragend={handleDragEnd}
                                    class={`group select-none cursor-grab rounded-xl border bg-white p-3.5 shadow-2xs transition active:cursor-grabbing dark:bg-[#171716] ${
                                        draggedTaskId === task.id
                                            ? 'border-zinc-200 opacity-50 ring-2 ring-zinc-400 dark:border-zinc-800'
                                            : isSelected
                                              ? 'border-indigo-500 ring-2 ring-indigo-500/20'
                                              : 'border-zinc-200 hover:border-zinc-300 dark:border-zinc-800 dark:hover:border-zinc-700'
                                    }`}
                                >
                                    <div class="mb-2 flex flex-wrap items-center gap-1.5">
                                        {#if bulkActionsEnabled}
                                            <input
                                                type="checkbox"
                                                aria-label={`Select task ${task.title}`}
                                                checked={isSelected}
                                                onchange={() => toggleTaskSelection(task.id)}
                                                class="h-3.5 w-3.5 rounded border-zinc-300 text-indigo-600 focus:ring-indigo-500 dark:border-zinc-700 dark:bg-zinc-900"
                                            />
                                        {/if}
                                        {#if task.project && projectStyle}
                                            <span
                                                class={`inline-flex items-center gap-1.5 rounded-full border px-2 py-0.5 text-[11px] font-medium ${projectStyle.badge}`}
                                            >
                                                <span class={`h-1.5 w-1.5 rounded-full ${projectStyle.dot}`}></span>
                                                {task.project.name}
                                            </span>
                                        {/if}
                                        <span
                                            class={`inline-flex items-center rounded-full border px-2 py-0.5 text-[11px] font-medium ${PRIORITY_STYLES[task.priority]}`}
                                        >
                                            {PRIORITY_LABELS[task.priority]}
                                        </span>
                                        {#if task.assignee}
                                            <span
                                                title={`Assigned to ${task.assignee.name}`}
                                                class="ml-auto inline-flex items-center gap-1 rounded-full border border-indigo-200/80 bg-indigo-50/70 px-1.5 py-0.5 text-[10px] font-medium text-indigo-700 dark:border-indigo-500/30 dark:bg-indigo-500/15 dark:text-indigo-300"
                                            >
                                                <span class="flex h-3.5 w-3.5 items-center justify-center rounded-full bg-indigo-600 text-[8px] font-bold text-white">
                                                    {userInitials(task.assignee.name)}
                                                </span>
                                                <span class="max-w-[84px] truncate">{task.assignee.name}</span>
                                            </span>
                                        {/if}
                                    </div>

                                    <button
                                        type="button"
                                        onclick={() => (selectedTaskId = task.id)}
                                        class={`text-left text-sm font-semibold tracking-tight hover:underline ${
                                            task.status === 'done'
                                                ? 'text-zinc-400 line-through dark:text-zinc-500'
                                                : 'text-zinc-900 dark:text-zinc-100'
                                        }`}
                                    >
                                        {task.title}
                                    </button>

                                    {#if task.description}
                                        <p class="mt-1 line-clamp-2 text-xs text-zinc-600 dark:text-zinc-400">
                                            {task.description}
                                        </p>
                                    {/if}

                                    {#if (task.labels?.length ?? 0) > 0}
                                        <div class="mt-2 flex flex-wrap gap-1">
                                            {#each task.labels ?? [] as lbl (lbl.id)}
                                                {@const lblStyle = getProjectColorStyle(lbl.color)}
                                                <span class={`inline-flex items-center gap-1 rounded-md border px-1.5 py-0.5 text-[10px] font-medium ${lblStyle.badge}`}>
                                                    <span class={`h-1 w-1 rounded-full ${lblStyle.dot}`}></span>
                                                    {lbl.name}
                                                </span>
                                            {/each}
                                        </div>
                                    {/if}

                                    {#if (task.subtasks?.length ?? 0) > 0 || (task.comments?.length ?? 0) > 0 || (task.attachments?.length ?? 0) > 0}
                                        {@const subtasks = task.subtasks ?? []}
                                        {@const doneSubtasks = subtasks.filter((s) => s.completed).length}
                                        <div class="mt-2.5 flex flex-wrap items-center gap-2 text-[11px] text-zinc-500 dark:text-zinc-400">
                                            {#if subtasks.length > 0}
                                                <span class="inline-flex items-center gap-1 rounded-md bg-zinc-100 px-1.5 py-0.5 font-medium tabular-nums dark:bg-zinc-800">
                                                    <svg class="h-3 w-3" viewBox="0 0 20 20" fill="currentColor">
                                                        <path
                                                            fill-rule="evenodd"
                                                            d="M16.704 4.153a.75.75 0 0 1 .143 1.052l-8 10.5a.75.75 0 0 1-1.127.075l-4.5-4.5a.75.75 0 0 1 1.06-1.06l3.894 3.893 7.48-9.817a.75.75 0 0 1 1.05-.143Z"
                                                            clip-rule="evenodd"
                                                        />
                                                    </svg>
                                                    {doneSubtasks}/{subtasks.length}
                                                </span>
                                            {/if}
                                            {#if (task.comments?.length ?? 0) > 0}
                                                <span class="inline-flex items-center gap-1 rounded-md bg-zinc-100 px-1.5 py-0.5 font-medium tabular-nums dark:bg-zinc-800">
                                                    <svg class="h-3 w-3" viewBox="0 0 20 20" fill="currentColor">
                                                        <path
                                                            fill-rule="evenodd"
                                                            d="M10 2c-4.418 0-8 2.91-8 6.5 0 1.655.76 3.165 2.01 4.303-.18.926-.64 2.028-1.456 2.861a.75.75 0 0 0 .535 1.275c1.545 0 2.93-.523 3.913-1.116A9.38 9.38 0 0 0 10 15c4.418 0 8-2.91 8-6.5S14.418 2 10 2Z"
                                                            clip-rule="evenodd"
                                                        />
                                                    </svg>
                                                    {task.comments?.length}
                                                </span>
                                            {/if}
                                            {#if (task.attachments?.length ?? 0) > 0}
                                                <span class="inline-flex items-center gap-1 rounded-md bg-zinc-100 px-1.5 py-0.5 font-medium tabular-nums dark:bg-zinc-800">
                                                    <svg class="h-3 w-3" viewBox="0 0 20 20" fill="currentColor">
                                                        <path
                                                            fill-rule="evenodd"
                                                            d="M15.621 4.379a3 3 0 0 0-4.242 0l-7 7a3 3 0 0 0 4.241 4.243h.001l.497-.5a.75.75 0 0 1 1.064 1.057l-.498.501-.002.002a4.5 4.5 0 0 1-6.364-6.364l7-7a4.5 4.5 0 0 1 6.368 6.36l-3.455 3.553A2.625 2.625 0 1 1 9.52 9.52l3.45-3.451a.75.75 0 1 1 1.061 1.06l-3.45 3.451a1.125 1.125 0 0 0 1.587 1.595l3.454-3.553a3 3 0 0 0 0-4.242Z"
                                                            clip-rule="evenodd"
                                                        />
                                                    </svg>
                                                    {task.attachments?.length}
                                                </span>
                                            {/if}
                                        </div>
                                    {/if}

                                    <div class="mt-3 flex items-center justify-between gap-2 border-t border-zinc-100 pt-2.5 dark:border-zinc-800">
                                        <div class="flex items-center gap-2">
                                            {#if task.due_date}
                                                <span class="text-[11px] text-zinc-500 dark:text-zinc-400">
                                                    {task.due_date}
                                                </span>
                                            {/if}
                                            {#if task.recurrence_rule}
                                                <span
                                                    title={`Repeats ${task.recurrence_rule}`}
                                                    class="rounded-full bg-emerald-50 px-1.5 py-0.5 text-[10px] font-medium capitalize text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300"
                                                >
                                                    ↻ {task.recurrence_rule}
                                                </span>
                                            {/if}
                                            <select
                                                aria-label={`Move ${task.title} to status`}
                                                value={task.status}
                                                onchange={(e) =>
                                                    moveTaskToStatus(task, e.currentTarget.value as TaskStatus)}
                                                class="rounded-md border border-zinc-200 bg-zinc-50 px-1.5 py-0.5 text-[11px] font-medium text-zinc-700 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-300"
                                            >
                                                <option value="todo">To Do</option>
                                                <option value="in_progress">In Progress</option>
                                                <option value="done">Done</option>
                                            </select>
                                        </div>

                                        <div class="flex items-center gap-1">
                                            <button
                                                type="button"
                                                onclick={() => (selectedTaskId = task.id)}
                                                class="rounded-md px-2 py-1 text-[11px] font-medium text-zinc-600 hover:bg-zinc-100 hover:text-zinc-900 dark:text-zinc-400 dark:hover:bg-zinc-800 dark:hover:text-zinc-100"
                                            >
                                                Details
                                            </button>
                                            <button
                                                type="button"
                                                onclick={() => openEditModal(task)}
                                                class="rounded-md px-2 py-1 text-[11px] font-medium text-zinc-600 hover:bg-zinc-100 hover:text-zinc-900 dark:text-zinc-400 dark:hover:bg-zinc-800 dark:hover:text-zinc-100"
                                            >
                                                Edit
                                            </button>
                                            <button
                                                type="button"
                                                disabled={deletingId === task.id}
                                                onclick={() => handleDelete(task)}
                                                class="rounded-md px-2 py-1 text-[11px] font-medium text-rose-600 hover:bg-rose-50 disabled:opacity-50 dark:text-rose-400 dark:hover:bg-rose-950/50"
                                            >
                                                Delete
                                            </button>
                                        </div>
                                    </div>
                                </article>
                            {/each}
                        {/if}
                    </div>
                </div>
            {/each}
        </section>
    {:else if viewMode === 'calendar'}
        <TaskCalendarView
            tasks={displayedTasks}
            onSelectTask={(id) => (selectedTaskId = id)}
            onCreateForDate={(isoDate) => openCreateModal('todo', isoDate)}
        />
    {:else}
        <!-- List View -->
        <section class="mt-5 space-y-3">
            {#if displayedTasks.length === 0}
                <div class="rounded-2xl border border-dashed border-zinc-300 bg-white p-10 text-center dark:border-zinc-800 dark:bg-[#141413]">
                    <p class="text-base font-medium text-zinc-900 dark:text-zinc-100">
                        {hasActiveFilters ? 'No tasks match your filters' : 'No tasks yet'}
                    </p>
                    <p class="mt-1 text-sm text-zinc-500 dark:text-zinc-400">
                        {hasActiveFilters
                            ? 'Try clearing your search or project filter to view all tasks.'
                            : 'Create your first task to start tracking progress in your workspace.'}
                    </p>
                    <div class="mt-4 flex justify-center gap-2">
                        {#if hasActiveFilters}
                            <button
                                type="button"
                                onclick={resetFilters}
                                class="rounded-lg border border-zinc-300 bg-white px-4 py-2 text-sm font-medium text-zinc-700 hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800"
                            >
                                Clear filters
                            </button>
                        {:else}
                            <button
                                type="button"
                                onclick={() => openCreateModal('todo')}
                                class="rounded-lg bg-zinc-900 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-800 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-white"
                            >
                                Create your first task
                            </button>
                        {/if}
                    </div>
                </div>
            {:else}
                {#each displayedTasks as task (task.id)}
                    {@const projectStyle = task.project ? getProjectColorStyle(task.project.color) : null}
                    {@const isSelected = selectedTaskIds.includes(task.id)}
                    <article
                        class={`flex flex-col justify-between gap-4 rounded-2xl border bg-white p-4 transition sm:flex-row sm:items-center sm:p-5 dark:bg-[#141413] ${
                            isSelected
                                ? 'border-indigo-500 ring-2 ring-indigo-500/20'
                                : 'border-zinc-200 hover:border-zinc-300 dark:border-zinc-800 dark:hover:border-zinc-700'
                        }`}
                    >
                        <div class="min-w-0 flex-1 space-y-1.5">
                            <div class="flex flex-wrap items-center gap-2">
                                {#if bulkActionsEnabled}
                                    <input
                                        type="checkbox"
                                        aria-label={`Select task ${task.title}`}
                                        checked={isSelected}
                                        onchange={() => toggleTaskSelection(task.id)}
                                        class="h-4 w-4 rounded border-zinc-300 text-indigo-600 focus:ring-indigo-500 dark:border-zinc-700 dark:bg-zinc-900"
                                    />
                                {/if}
                                {#if task.project && projectStyle}
                                    <span
                                        class={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-medium ${projectStyle.badge}`}
                                    >
                                        <span class={`h-1.5 w-1.5 rounded-full ${projectStyle.dot}`}></span>
                                        {task.project.name}
                                    </span>
                                {/if}
                                <span
                                    class={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium ${STATUS_STYLES[task.status]}`}
                                >
                                    {STATUS_LABELS[task.status]}
                                </span>
                                <span
                                    class={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium ${PRIORITY_STYLES[task.priority]}`}
                                >
                                    {PRIORITY_LABELS[task.priority]} Priority
                                </span>
                                {#if task.due_date}
                                    <span class="inline-flex items-center gap-1 text-xs text-zinc-500 dark:text-zinc-400">
                                        Due {task.due_date}
                                    </span>
                                {/if}
                                {#if task.assignee}
                                    <span class="inline-flex items-center gap-1.5 rounded-full border border-indigo-200/80 bg-indigo-50/70 px-2 py-0.5 text-xs font-medium text-indigo-700 dark:border-indigo-500/30 dark:bg-indigo-500/15 dark:text-indigo-300">
                                        <span class="flex h-4 w-4 items-center justify-center rounded-full bg-indigo-600 text-[9px] font-bold text-white">
                                            {userInitials(task.assignee.name)}
                                        </span>
                                        {task.assignee.name}
                                    </span>
                                {/if}
                                {#each task.labels ?? [] as lbl (lbl.id)}
                                    {@const lblStyle = getProjectColorStyle(lbl.color)}
                                    <span class={`inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-[11px] font-medium ${lblStyle.badge}`}>
                                        <span class={`h-1.5 w-1.5 rounded-full ${lblStyle.dot}`}></span>
                                        {lbl.name}
                                    </span>
                                {/each}
                            </div>

                            <button
                                type="button"
                                onclick={() => (selectedTaskId = task.id)}
                                class={`text-left text-base font-semibold tracking-tight hover:underline ${
                                    task.status === 'done'
                                        ? 'text-zinc-400 line-through dark:text-zinc-500'
                                        : 'text-zinc-900 dark:text-zinc-100'
                                }`}
                            >
                                {task.title}
                            </button>

                            {#if task.description}
                                <p class="line-clamp-2 text-sm text-zinc-600 dark:text-zinc-400">{task.description}</p>
                            {/if}

                            {#if (task.subtasks?.length ?? 0) > 0 || (task.comments?.length ?? 0) > 0 || (task.attachments?.length ?? 0) > 0}
                                {@const subtasks = task.subtasks ?? []}
                                {@const doneSubtasks = subtasks.filter((s) => s.completed).length}
                                <div class="flex flex-wrap items-center gap-2 pt-1 text-xs text-zinc-500 dark:text-zinc-400">
                                    {#if subtasks.length > 0}
                                        <span>✓ {doneSubtasks}/{subtasks.length} subtasks</span>
                                    {/if}
                                    {#if (task.comments?.length ?? 0) > 0}
                                        <span>· {task.comments?.length} comments</span>
                                    {/if}
                                    {#if (task.attachments?.length ?? 0) > 0}
                                        <span>· {task.attachments?.length} files</span>
                                    {/if}
                                </div>
                            {/if}
                        </div>

                        <div class="flex shrink-0 flex-wrap items-center gap-2">
                            <button
                                type="button"
                                onclick={() => (selectedTaskId = task.id)}
                                class="rounded-lg border border-zinc-200 bg-white px-3 py-1.5 text-xs font-medium text-zinc-700 transition hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800"
                            >
                                Details
                            </button>

                            <select
                                aria-label={`Change status for ${task.title}`}
                                value={task.status}
                                onchange={(e) => moveTaskToStatus(task, e.currentTarget.value as TaskStatus)}
                                class="rounded-lg border border-zinc-200 bg-zinc-50 px-2.5 py-1.5 text-xs font-medium text-zinc-700 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200"
                            >
                                <option value="todo">To Do</option>
                                <option value="in_progress">In Progress</option>
                                <option value="done">Done</option>
                            </select>

                            <button
                                type="button"
                                onclick={() => openEditModal(task)}
                                class="rounded-lg border border-zinc-200 bg-white px-3 py-1.5 text-xs font-medium text-zinc-700 transition hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800"
                            >
                                Edit
                            </button>

                            <button
                                type="button"
                                disabled={deletingId === task.id}
                                onclick={() => handleDelete(task)}
                                class="rounded-lg border border-rose-200 bg-rose-50 px-3 py-1.5 text-xs font-medium text-rose-700 transition hover:bg-rose-100 disabled:opacity-50 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300 dark:hover:bg-rose-950/80"
                            >
                                {deletingId === task.id ? 'Deleting...' : 'Delete'}
                            </button>
                        </div>
                    </article>
                {/each}
            {/if}
        </section>
    {/if}

    <!-- Create / Edit Task Modal -->
    {#if modalOpen}
        <div class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-950/60 p-4 backdrop-blur-xs">
            <div class="w-full max-w-lg rounded-2xl border border-zinc-200 bg-white p-6 shadow-xl dark:border-zinc-800 dark:bg-[#141413]">
                <div class="mb-5 flex items-center justify-between">
                    <h2 class="text-lg font-semibold tracking-tight">
                        {editingTask ? 'Edit Task' : 'Create New Task'}
                    </h2>
                    <button
                        type="button"
                        onclick={closeModal}
                        class="rounded-lg p-1.5 text-zinc-500 hover:bg-zinc-100 dark:text-zinc-400 dark:hover:bg-zinc-800"
                        aria-label="Close modal"
                    >
                        <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                            <path d="M6.28 5.22a.75.75 0 0 0-1.06 1.06L8.94 10l-3.72 3.72a.75.75 0 1 0 1.06 1.06L10 11.06l3.72 3.72a.75.75 0 1 0 1.06-1.06L11.06 10l3.72-3.72a.75.75 0 0 0-1.06-1.06L10 8.94 6.28 5.22Z" />
                        </svg>
                    </button>
                </div>

                <form onsubmit={submitTaskForm} class="space-y-4">
                    <div>
                        <label
                            for="task-title"
                            class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300"
                        >
                            Title
                        </label>
                        <input
                            id="task-title"
                            name="title"
                            type="text"
                            required
                            bind:value={modalTitle}
                            placeholder="e.g., Ship authentication flow"
                            class="w-full rounded-lg border border-zinc-300 bg-white px-3.5 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                        />
                        {#if modalErrors.title}
                            <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{modalErrors.title}</p>
                        {/if}
                    </div>

                    <div class="grid gap-4 sm:grid-cols-2">
                        <div>
                            <label
                                for="task-project"
                                class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300"
                            >
                                Project / Category
                            </label>
                            <select
                                id="task-project"
                                name="project_id"
                                bind:value={modalProjectId}
                                onchange={() => {
                                    modalLabelIds = [];
                                    if (
                                        modalAssigneeId &&
                                        !modalAssignees.some((u) => String(u.id) === modalAssigneeId)
                                    ) {
                                        modalAssigneeId = '';
                                    }
                                }}
                                class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                            >
                                <option value="">Uncategorized</option>
                                {#each projects as project (project.id)}
                                    <option value={String(project.id)}>{project.name}</option>
                                {/each}
                            </select>
                            {#if modalErrors.project_id}
                                <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{modalErrors.project_id}</p>
                            {/if}
                        </div>

                        <div>
                            <label
                                for="task-assignee"
                                class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300"
                            >
                                Assignee
                            </label>
                            <select
                                id="task-assignee"
                                name="assignee_id"
                                bind:value={modalAssigneeId}
                                class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                            >
                                <option value="">Unassigned</option>
                                {#each modalAssignees as person (person.id)}
                                    <option value={String(person.id)}>{person.name}</option>
                                {/each}
                            </select>
                            {#if modalErrors.assignee_id}
                                <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{modalErrors.assignee_id}</p>
                            {/if}
                        </div>
                    </div>

                    {#if modalLabels.length > 0}
                        <div>
                            <span class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300">
                                Labels
                            </span>
                            <div class="flex flex-wrap gap-1.5">
                                {#each modalLabels as lbl (lbl.id)}
                                    {@const lblStyle = getProjectColorStyle(lbl.color)}
                                    {@const checked = modalLabelIds.includes(lbl.id)}
                                    <button
                                        type="button"
                                        onclick={() => toggleModalLabel(lbl.id)}
                                        class={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-xs font-medium transition ${
                                            checked
                                                ? `${lblStyle.badge} ring-1 ${lblStyle.ring}`
                                                : 'border-zinc-200 bg-white text-zinc-600 hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-400'
                                        }`}
                                    >
                                        <span class={`h-1.5 w-1.5 rounded-full ${lblStyle.dot}`}></span>
                                        <span>{lbl.name}</span>
                                    </button>
                                {/each}
                            </div>
                        </div>
                    {/if}

                    <div>
                        <label
                            for="task-description"
                            class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300"
                        >
                            Description
                        </label>
                        <textarea
                            id="task-description"
                            name="description"
                            rows={3}
                            bind:value={modalDescription}
                            placeholder="Optional notes or acceptance criteria..."
                            class="w-full rounded-lg border border-zinc-300 bg-white px-3.5 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                        ></textarea>
                        {#if modalErrors.description}
                            <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{modalErrors.description}</p>
                        {/if}
                    </div>

                    <div class="grid gap-4 sm:grid-cols-3">
                        <div>
                            <label
                                for="task-status"
                                class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300"
                            >
                                Status
                            </label>
                            <select
                                id="task-status"
                                name="status"
                                bind:value={modalStatus}
                                class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                            >
                                <option value="todo">To Do</option>
                                <option value="in_progress">In Progress</option>
                                <option value="done">Done</option>
                            </select>
                            {#if modalErrors.status}
                                <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{modalErrors.status}</p>
                            {/if}
                        </div>

                        <div>
                            <label
                                for="task-priority"
                                class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300"
                            >
                                Priority
                            </label>
                            <select
                                id="task-priority"
                                name="priority"
                                bind:value={modalPriority}
                                class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                            >
                                <option value="low">Low</option>
                                <option value="medium">Medium</option>
                                <option value="high">High</option>
                            </select>
                            {#if modalErrors.priority}
                                <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{modalErrors.priority}</p>
                            {/if}
                        </div>

                        <div>
                            <label
                                for="task-due-date"
                                class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300"
                            >
                                Due Date
                            </label>
                            <input
                                id="task-due-date"
                                name="due_date"
                                type="date"
                                bind:value={modalDueDate}
                                class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                            />
                            {#if modalErrors.due_date}
                                <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{modalErrors.due_date}</p>
                            {/if}
                        </div>
                    </div>

                    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                        <div>
                            <label
                                for="task-recurrence"
                                class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300"
                            >
                                Repeat
                            </label>
                            <select
                                id="task-recurrence"
                                name="recurrence_rule"
                                bind:value={modalRecurrenceRule}
                                class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                            >
                                <option value="">Does not repeat</option>
                                <option value="daily">Daily</option>
                                <option value="weekly">Weekly</option>
                                <option value="monthly">Monthly</option>
                            </select>
                        </div>
                        {#if modalRecurrenceRule}
                            <div>
                                <label
                                    for="task-recurrence-interval"
                                    class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300"
                                >
                                    Every (interval)
                                </label>
                                <input
                                    id="task-recurrence-interval"
                                    name="recurrence_interval"
                                    type="number"
                                    min="1"
                                    max="30"
                                    bind:value={modalRecurrenceInterval}
                                    class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                                />
                            </div>
                        {/if}
                    </div>

                    <div class="flex items-center justify-end gap-2 pt-3">
                        <button
                            type="button"
                            onclick={closeModal}
                            class="rounded-lg border border-zinc-200 bg-white px-4 py-2 text-sm font-medium text-zinc-700 hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800"
                        >
                            Cancel
                        </button>
                        <button
                            type="submit"
                            disabled={modalSaving}
                            class="rounded-lg bg-zinc-900 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-800 disabled:opacity-60 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-white"
                        >
                            {modalSaving ? 'Saving...' : editingTask ? 'Save changes' : 'Create task'}
                        </button>
                    </div>
                </form>
            </div>
        </div>
    {/if}

    {#if bulkActionsEnabled && selectedTaskIds.length > 0}
        <div
            role="region"
            aria-label="Bulk task actions"
            class="fixed bottom-5 left-1/2 z-40 flex -translate-x-1/2 flex-wrap items-center gap-2 rounded-2xl border border-zinc-200 bg-white/95 px-4 py-2.5 shadow-2xl backdrop-blur-md dark:border-zinc-700 dark:bg-zinc-900/95"
        >
            <span class="text-xs font-semibold text-zinc-800 dark:text-zinc-100">
                {selectedTaskIds.length} selected
            </span>
            <span class="h-4 w-px bg-zinc-200 dark:bg-zinc-700"></span>
            <select
                aria-label="Bulk change status"
                disabled={bulkBusy}
                onchange={(e) => {
                    const val = e.currentTarget.value;
                    if (val) {
                        runBulkAction('status', val);
                        e.currentTarget.value = '';
                    }
                }}
                class="rounded-lg border border-zinc-200 bg-zinc-50 px-2.5 py-1 text-xs font-medium text-zinc-700 dark:border-zinc-700 dark:bg-zinc-800 dark:text-zinc-200"
            >
                <option value="">Set status...</option>
                <option value="todo">To Do</option>
                <option value="in_progress">In Progress</option>
                <option value="done">Done</option>
            </select>
            <select
                aria-label="Bulk change priority"
                disabled={bulkBusy}
                onchange={(e) => {
                    const val = e.currentTarget.value;
                    if (val) {
                        runBulkAction('priority', val);
                        e.currentTarget.value = '';
                    }
                }}
                class="rounded-lg border border-zinc-200 bg-zinc-50 px-2.5 py-1 text-xs font-medium text-zinc-700 dark:border-zinc-700 dark:bg-zinc-800 dark:text-zinc-200"
            >
                <option value="">Set priority...</option>
                <option value="low">Low</option>
                <option value="medium">Medium</option>
                <option value="high">High</option>
            </select>
            <button
                type="button"
                disabled={bulkBusy}
                onclick={() => runBulkAction('delete')}
                class="rounded-lg border border-rose-200 bg-rose-50 px-2.5 py-1 text-xs font-medium text-rose-700 hover:bg-rose-100 disabled:opacity-50 dark:border-rose-900/60 dark:bg-rose-950/50 dark:text-rose-300"
            >
                Delete
            </button>
            <button
                type="button"
                onclick={() => (selectedTaskIds = [])}
                class="rounded-lg px-2 py-1 text-xs font-medium text-zinc-500 hover:bg-zinc-100 dark:text-zinc-400 dark:hover:bg-zinc-800"
            >
                Clear
            </button>
        </div>
    {/if}

    {#if selectedTask}
        <TaskDetailDrawer
            task={selectedTask}
            {projects}
            currentUser={user}
            onClose={() => (selectedTaskId = null)}
            onEdit={(task) => openEditModal(task)}
            onDelete={(task) => handleDelete(task)}
            onStatusChange={(task, nextStatus) => moveTaskToStatus(task, nextStatus)}
        />
    {/if}

    <ProjectMembersModal
        project={membersModalProject}
        currentUserId={user?.id ?? null}
        onClose={() => (membersModalProjectId = null)}
    />
</AppLayout>
