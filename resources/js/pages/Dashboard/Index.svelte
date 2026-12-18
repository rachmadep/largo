<script lang="ts">
    import { Form, router, usePage } from '@inertiajs/svelte';
    import AppLayout from '@/layouts/AppLayout.svelte';
    import type { SharedProps, Task, TaskFilters, TaskPriority, TaskStats, TaskStatus } from '@/types';

    interface Props {
        tasks: Task[];
        stats: TaskStats;
        filters: TaskFilters;
    }

    let { tasks, stats, filters }: Props = $props();
    const page = usePage<SharedProps>();
    const user = $derived(page.props.auth?.user ?? null);

    let search = $state('');
    let statusFilter = $state('');
    let priorityFilter = $state('');

    let modalOpen = $state(false);
    let editingTask = $state<Task | null>(null);
    let deletingId = $state<number | null>(null);

    $effect(() => {
        search = filters.search ?? '';
        statusFilter = filters.status ?? '';
        priorityFilter = filters.priority ?? '';
    });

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

    const completionRate = $derived(stats.total > 0 ? Math.round((stats.done / stats.total) * 100) : 0);
    const hasActiveFilters = $derived(Boolean(filters.search || filters.status || filters.priority));

    function applyFilters(next: { search?: string; status?: string; priority?: string } = {}) {
        const params: Record<string, string> = {};
        const q = (next.search ?? search).trim();
        const st = next.status ?? statusFilter;
        const pr = next.priority ?? priorityFilter;

        if (q) params.search = q;
        if (st) params.status = st;
        if (pr) params.priority = pr;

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
        router.get('/dashboard', {}, { preserveState: true, preserveScroll: true, replace: true });
    }

    function openCreateModal() {
        editingTask = null;
        modalOpen = true;
    }

    function openEditModal(task: Task) {
        editingTask = task;
        modalOpen = true;
    }

    function closeModal() {
        modalOpen = false;
        editingTask = null;
    }

    function handleQuickStatusChange(task: Task, nextStatus: TaskStatus) {
        router.patch(`/tasks/${task.id}`, { status: nextStatus }, { preserveScroll: true });
    }

    function handleDelete(task: Task) {
        if (!window.confirm(`Delete "${task.title}"? This action cannot be undone.`)) {
            return;
        }
        deletingId = task.id;
        router.delete(`/tasks/${task.id}`, {
            preserveScroll: true,
            onFinish: () => {
                deletingId = null;
            },
        });
    }
</script>

<AppLayout title="Dashboard" description={user ? `Welcome back, ${user.name}` : undefined}>
    {#snippet actions()}
        <button
            type="button"
            onclick={openCreateModal}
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
                {stats.total}
            </p>
            <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">{stats.todo} waiting in To Do</p>
        </div>

        <div class="rounded-2xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#141413]">
            <p class="text-xs font-medium tracking-wide text-zinc-500 uppercase dark:text-zinc-400">In Progress</p>
            <p class="mt-2 text-3xl font-semibold tracking-tight text-blue-600 tabular-nums dark:text-blue-400">
                {stats.in_progress}
            </p>
            <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">Currently active</p>
        </div>

        <div class="rounded-2xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#141413]">
            <p class="text-xs font-medium tracking-wide text-zinc-500 uppercase dark:text-zinc-400">Completed</p>
            <p class="mt-2 text-3xl font-semibold tracking-tight text-emerald-600 tabular-nums dark:text-emerald-400">
                {stats.done}
            </p>
            <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">{completionRate}% completion rate</p>
        </div>

        <div class="rounded-2xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#141413]">
            <p class="text-xs font-medium tracking-wide text-zinc-500 uppercase dark:text-zinc-400">High Priority Open</p>
            <p class="mt-2 text-3xl font-semibold tracking-tight text-rose-600 tabular-nums dark:text-rose-400">
                {stats.high_priority}
            </p>
            <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">Urgent unfinished tasks</p>
        </div>
    </section>

    <!-- Progress Bar -->
    <section class="mt-5 rounded-2xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#141413]">
        <div class="mb-2 flex items-center justify-between text-sm">
            <span class="font-medium text-zinc-700 dark:text-zinc-300">Workspace Progress</span>
            <span class="font-semibold text-zinc-900 tabular-nums dark:text-zinc-100">
                {stats.done} / {stats.total} done ({completionRate}%)
            </span>
        </div>
        <div class="h-2.5 w-full overflow-hidden rounded-full bg-zinc-100 dark:bg-zinc-800">
            <div
                class="h-full rounded-full bg-emerald-500 transition-all duration-300"
                style={`width: ${completionRate}%`}
            ></div>
        </div>
    </section>

    <!-- Filter Toolbar -->
    <section class="mt-6 rounded-2xl border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#141413]">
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

    <!-- Task List -->
    <section class="mt-5 space-y-3">
        {#if tasks.length === 0}
            <div class="rounded-2xl border border-dashed border-zinc-300 bg-white p-10 text-center dark:border-zinc-800 dark:bg-[#141413]">
                <p class="text-base font-medium text-zinc-900 dark:text-zinc-100">
                    {hasActiveFilters ? 'No tasks match your filters' : 'No tasks yet'}
                </p>
                <p class="mt-1 text-sm text-zinc-500 dark:text-zinc-400">
                    {hasActiveFilters
                        ? 'Try clearing your search or status filter to view all tasks.'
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
                            onclick={openCreateModal}
                            class="rounded-lg bg-zinc-900 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-800 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-white"
                        >
                            Create your first task
                        </button>
                    {/if}
                </div>
            </div>
        {:else}
            {#each tasks as task (task.id)}
                <article class="flex flex-col justify-between gap-4 rounded-2xl border border-zinc-200 bg-white p-4 transition hover:border-zinc-300 sm:flex-row sm:items-center sm:p-5 dark:border-zinc-800 dark:bg-[#141413] dark:hover:border-zinc-700">
                    <div class="min-w-0 flex-1 space-y-1.5">
                        <div class="flex flex-wrap items-center gap-2">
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
                                    <svg class="h-3.5 w-3.5" viewBox="0 0 20 20" fill="currentColor">
                                        <path
                                            fill-rule="evenodd"
                                            d="M5.75 2a.75.75 0 0 1 .75.75V4h7V2.75a.75.75 0 0 1 1.5 0V4h.25A2.75 2.75 0 0 1 18 6.75v8.5A2.75 2.75 0 0 1 15.25 18H4.75A2.75 2.75 0 0 1 2 15.25v-8.5A2.75 2.75 0 0 1 4.75 4H5V2.75A.75.75 0 0 1 5.75 2Zm-1 5.5c-.69 0-1.25.56-1.25 1.25v6.5c0 .69.56 1.25 1.25 1.25h10.5c.69 0 1.25-.56 1.25-1.25v-6.5c0-.69-.56-1.25-1.25-1.25H4.75Z"
                                            clip-rule="evenodd"
                                        />
                                    </svg>
                                    Due {task.due_date}
                                </span>
                            {/if}
                        </div>

                        <h2
                            class={`text-base font-semibold tracking-tight ${
                                task.status === 'done'
                                    ? 'text-zinc-400 line-through dark:text-zinc-500'
                                    : 'text-zinc-900 dark:text-zinc-100'
                            }`}
                        >
                            {task.title}
                        </h2>

                        {#if task.description}
                            <p class="line-clamp-2 text-sm text-zinc-600 dark:text-zinc-400">{task.description}</p>
                        {/if}
                    </div>

                    <div class="flex shrink-0 flex-wrap items-center gap-2">
                        <select
                            aria-label={`Change status for ${task.title}`}
                            value={task.status}
                            onchange={(e) => handleQuickStatusChange(task, e.currentTarget.value as TaskStatus)}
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

                {#key editingTask ? `edit-${editingTask.id}` : 'create-task'}
                    <Form
                        action={editingTask ? `/tasks/${editingTask.id}` : '/tasks'}
                        method={editingTask ? 'patch' : 'post'}
                        onSuccess={closeModal}
                        options={{ preserveScroll: true }}
                        class="space-y-4"
                    >
                        {#snippet children({ errors, processing })}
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
                                    value={editingTask?.title ?? ''}
                                    placeholder="e.g., Ship authentication flow"
                                    class="w-full rounded-lg border border-zinc-300 bg-white px-3.5 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                                />
                                {#if errors.title}
                                    <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.title}</p>
                                {/if}
                            </div>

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
                                    value={editingTask?.description ?? ''}
                                    placeholder="Optional notes or acceptance criteria..."
                                    class="w-full rounded-lg border border-zinc-300 bg-white px-3.5 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                                ></textarea>
                                {#if errors.description}
                                    <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.description}</p>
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
                                        value={editingTask?.status ?? 'todo'}
                                        class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                                    >
                                        <option value="todo">To Do</option>
                                        <option value="in_progress">In Progress</option>
                                        <option value="done">Done</option>
                                    </select>
                                    {#if errors.status}
                                        <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.status}</p>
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
                                        value={editingTask?.priority ?? 'medium'}
                                        class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                                    >
                                        <option value="low">Low</option>
                                        <option value="medium">Medium</option>
                                        <option value="high">High</option>
                                    </select>
                                    {#if errors.priority}
                                        <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.priority}</p>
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
                                        value={editingTask?.due_date ?? ''}
                                        class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                                    />
                                    {#if errors.due_date}
                                        <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.due_date}</p>
                                    {/if}
                                </div>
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
                                    disabled={processing}
                                    class="rounded-lg bg-zinc-900 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-800 disabled:opacity-60 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-white"
                                >
                                    {processing ? 'Saving...' : editingTask ? 'Save changes' : 'Create task'}
                                </button>
                            </div>
                        {/snippet}
                    </Form>
                {/key}
            </div>
        </div>
    {/if}
</AppLayout>
