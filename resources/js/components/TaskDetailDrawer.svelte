<script lang="ts">
    import { Form, router } from '@inertiajs/svelte';
    import { renderMarkdown } from '@/lib/markdown';
    import { getProjectColorStyle } from '@/lib/projectColors';
    import type { Attachment, Comment, Project, Subtask, Task, TaskPriority, TaskStatus, User } from '@/types';

    interface Props {
        task: Task;
        projects: Project[];
        currentUser: User | null;
        onClose: () => void;
        onEdit: (task: Task) => void;
        onDelete: (task: Task) => void;
        onStatusChange: (task: Task, status: TaskStatus) => void;
    }

    let { task, projects, currentUser, onClose, onEdit, onDelete, onStatusChange }: Props = $props();

    const subtasks = $derived(task.subtasks ?? []);
    const comments = $derived(task.comments ?? []);
    const attachments = $derived(task.attachments ?? []);
    const timeEntries = $derived(task.time_entries ?? []);
    const taskLabels = $derived(task.labels ?? []);

    const activeMyTimer = $derived(
        timeEntries.find((e) => e.ended_at === null && e.user_id === currentUser?.id) ?? null,
    );
    const totalLoggedSeconds = $derived(
        timeEntries.reduce((acc, e) => acc + (e.ended_at ? e.duration_seconds : 0), 0),
    );

    let nowTick = $state(Date.now());
    let manualMinutes = $state('30');
    let manualNote = $state('');
    let timeBusy = $state(false);

    $effect(() => {
        if (!activeMyTimer) return;
        const interval = window.setInterval(() => {
            nowTick = Date.now();
        }, 1000);
        return () => window.clearInterval(interval);
    });

    const liveElapsedSeconds = $derived(
        activeMyTimer
            ? Math.max(0, Math.floor((nowTick - new Date(activeMyTimer.started_at).getTime()) / 1000))
            : 0,
    );

    function formatTimer(secs: number): string {
        const h = Math.floor(secs / 3600);
        const m = Math.floor((secs % 3600) / 60);
        const s = secs % 60;
        if (h > 0) {
            return `${h}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
        }
        return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
    }

    function formatLogged(secs: number): string {
        const h = Math.floor(secs / 3600);
        const m = Math.floor((secs % 3600) / 60);
        if (h > 0) return `${h}h ${m}m`;
        if (m > 0) return `${m}m`;
        return `${secs}s`;
    }

    function startTimer() {
        timeBusy = true;
        router.post(
            `/tasks/${task.id}/timer/start`,
            {},
            {
                preserveScroll: true,
                preserveState: true,
                onFinish: () => {
                    timeBusy = false;
                },
            },
        );
    }

    function stopTimer() {
        timeBusy = true;
        router.post(
            `/tasks/${task.id}/timer/stop`,
            {},
            {
                preserveScroll: true,
                preserveState: true,
                onFinish: () => {
                    timeBusy = false;
                },
            },
        );
    }

    function logManualTime(event: SubmitEvent) {
        event.preventDefault();
        const mins = Number(manualMinutes);
        if (!mins || mins < 1) return;
        timeBusy = true;
        router.post(
            `/tasks/${task.id}/time-entries`,
            {
                duration_minutes: mins,
                note: manualNote.trim() || null,
            },
            {
                preserveScroll: true,
                preserveState: true,
                onSuccess: () => {
                    manualNote = '';
                    manualMinutes = '30';
                },
                onFinish: () => {
                    timeBusy = false;
                },
            },
        );
    }

    function deleteTimeEntry(entryId: number) {
        router.delete(`/tasks/${task.id}/time-entries/${entryId}`, {
            preserveScroll: true,
            preserveState: true,
        });
    }
    const projectLabels = $derived(
        task.project_id ? (projects.find((p) => p.id === task.project_id)?.labels ?? []) : [],
    );

    const mentionCandidates = $derived.by(() => {
        const proj = task.project_id ? projects.find((p) => p.id === task.project_id) : undefined;
        const users: User[] = [];
        if (proj?.user) users.push(proj.user);
        for (const m of proj?.members ?? []) {
            if (m.user && !users.some((u) => u.id === m.user!.id)) {
                users.push(m.user);
            }
        }
        return users
            .filter((u) => u.id !== currentUser?.id)
            .map((u) => ({
                id: u.id,
                name: u.name,
                email: u.email,
                handle: u.email.split('@')[0]?.toLowerCase() ?? u.name.toLowerCase().replace(/\s+/g, '.'),
            }));
    });

    let commentDraft = $state('');
    let commentTextarea = $state<HTMLTextAreaElement | null>(null);
    let mentionQuery = $state<string | null>(null);

    const filteredMentions = $derived.by(() => {
        if (mentionQuery === null) return [];
        const needle = mentionQuery.toLowerCase();
        return mentionCandidates
            .filter(
                (c) =>
                    c.handle.includes(needle) ||
                    c.name.toLowerCase().includes(needle) ||
                    c.email.toLowerCase().includes(needle),
            )
            .slice(0, 5);
    });

    function handleCommentInput(event: Event) {
        const el = event.currentTarget as HTMLTextAreaElement;
        commentDraft = el.value;
        const beforeCursor = el.value.slice(0, el.selectionStart ?? el.value.length);
        const m = beforeCursor.match(/(?:^|\s)@([a-zA-Z0-9._-]*)$/);
        mentionQuery = m ? m[1] : null;
    }

    function insertMention(handle: string) {
        const el = commentTextarea;
        const cursor = el?.selectionStart ?? commentDraft.length;
        const before = commentDraft.slice(0, cursor);
        const after = commentDraft.slice(cursor);
        const replaced = before.replace(/@([a-zA-Z0-9._-]*)$/, `@${handle} `);
        commentDraft = replaced + after;
        mentionQuery = null;
        window.requestAnimationFrame(() => {
            if (el) {
                el.focus();
                el.setSelectionRange(replaced.length, replaced.length);
            }
        });
    }

    function toggleTaskLabel(labelId: number) {
        const currentIds = taskLabels.map((l) => l.id);
        const nextIds = currentIds.includes(labelId)
            ? currentIds.filter((id) => id !== labelId)
            : [...currentIds, labelId];
        router.patch(
            `/tasks/${task.id}`,
            { label_ids: nextIds },
            { preserveScroll: true, preserveState: true },
        );
    }

    const completedSubtasks = $derived(subtasks.filter((s) => s.completed).length);
    const subtaskProgress = $derived(
        subtasks.length > 0 ? Math.round((completedSubtasks / subtasks.length) * 100) : 0,
    );

    const projectStyle = $derived(task.project ? getProjectColorStyle(task.project.color) : null);

    const availableAssignees = $derived.by(() => {
        const list: User[] = [];
        const seen = new Set<number>();
        const pushUser = (candidate?: User | null) => {
            if (candidate && !seen.has(candidate.id)) {
                seen.add(candidate.id);
                list.push(candidate);
            }
        };

        const project = task.project_id ? projects.find((p) => p.id === task.project_id) : null;
        if (project) {
            pushUser(project.user);
            for (const member of project.members ?? []) {
                pushUser(member.user);
            }
        } else {
            pushUser(currentUser);
        }
        pushUser(task.assignee);
        return list;
    });

    function changeAssignee(nextValue: string) {
        const nextID = nextValue ? Number(nextValue) : null;
        router.patch(
            `/tasks/${task.id}`,
            { assignee_id: nextID },
            { preserveScroll: true, preserveState: true },
        );
    }

    const PRIORITY_STYLES: Record<TaskPriority, string> = {
        low: 'border-zinc-200 bg-zinc-50 text-zinc-600 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-400',
        medium:
            'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-900/60 dark:bg-amber-950/50 dark:text-amber-300',
        high: 'border-rose-200 bg-rose-50 text-rose-700 dark:border-rose-900/60 dark:bg-rose-950/50 dark:text-rose-300',
    };

    const PRIORITY_LABELS: Record<TaskPriority, string> = {
        low: 'Low',
        medium: 'Medium',
        high: 'High',
    };

    function handleKeydown(e: KeyboardEvent) {
        if (e.key === 'Escape') {
            onClose();
        }
    }

    function toggleSubtask(subtask: Subtask) {
        router.patch(
            `/tasks/${task.id}/subtasks/${subtask.id}`,
            { completed: !subtask.completed },
            { preserveScroll: true, preserveState: true },
        );
    }

    function deleteSubtask(subtask: Subtask) {
        router.delete(`/tasks/${task.id}/subtasks/${subtask.id}`, {
            preserveScroll: true,
            preserveState: true,
        });
    }

    function deleteComment(comment: Comment) {
        router.delete(`/tasks/${task.id}/comments/${comment.id}`, {
            preserveScroll: true,
            preserveState: true,
        });
    }

    function deleteAttachment(attachment: Attachment) {
        if (!window.confirm(`Delete attachment "${attachment.name}"?`)) {
            return;
        }
        router.delete(`/tasks/${task.id}/attachments/${attachment.id}`, {
            preserveScroll: true,
            preserveState: true,
        });
    }

    function formatFileSize(bytes: number): string {
        if (bytes < 1024) return `${bytes} B`;
        if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
        return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
    }

    function formatTimestamp(iso: string): string {
        const date = new Date(iso);
        if (Number.isNaN(date.getTime())) return '';
        return date.toLocaleString(undefined, {
            month: 'short',
            day: 'numeric',
            hour: '2-digit',
            minute: '2-digit',
        });
    }

    function authorInitials(name?: string): string {
        return (name ?? 'U')
            .split(' ')
            .filter(Boolean)
            .slice(0, 2)
            .map((part) => part[0]?.toUpperCase() ?? '')
            .join('');
    }
</script>

<svelte:window onkeydown={handleKeydown} />

<button
    type="button"
    aria-label="Close task details"
    onclick={onClose}
    class="fixed inset-0 z-40 bg-zinc-950/50 backdrop-blur-xs"
></button>

<aside
    aria-label="Task details"
    class="fixed inset-y-0 right-0 z-50 flex w-full max-w-xl flex-col border-l border-zinc-200 bg-white shadow-2xl dark:border-zinc-800 dark:bg-[#141413]"
>
    <!-- Header -->
    <div class="flex items-start justify-between gap-4 border-b border-zinc-200 px-6 py-5 dark:border-zinc-800">
        <div class="min-w-0 flex-1 space-y-2">
            <div class="flex flex-wrap items-center gap-2">
                {#if task.project && projectStyle}
                    <span
                        class={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-medium ${projectStyle.badge}`}
                    >
                        <span class={`h-1.5 w-1.5 rounded-full ${projectStyle.dot}`}></span>
                        {task.project.name}
                    </span>
                {/if}
                <span
                    class={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium ${PRIORITY_STYLES[task.priority]}`}
                >
                    {PRIORITY_LABELS[task.priority]} Priority
                </span>
                {#if task.due_date}
                    <span class="text-xs text-zinc-500 dark:text-zinc-400">Due {task.due_date}</span>
                {/if}
                {#if task.recurrence_rule}
                    <span class="rounded-full border border-emerald-200 bg-emerald-50 px-2 py-0.5 text-[11px] font-medium capitalize text-emerald-700 dark:border-emerald-900/60 dark:bg-emerald-950/50 dark:text-emerald-300">
                        ↻ {task.recurrence_rule}{(task.recurrence_interval ?? 1) > 1 ? ` ×${task.recurrence_interval}` : ''}
                    </span>
                {/if}
            </div>
            <h2 class="text-lg font-semibold tracking-tight text-zinc-900 dark:text-zinc-100">
                {task.title}
            </h2>
        </div>

        <button
            type="button"
            onclick={onClose}
            aria-label="Close drawer"
            class="rounded-lg p-1.5 text-zinc-500 hover:bg-zinc-100 dark:text-zinc-400 dark:hover:bg-zinc-800"
        >
            <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                <path d="M6.28 5.22a.75.75 0 0 0-1.06 1.06L8.94 10l-3.72 3.72a.75.75 0 1 0 1.06 1.06L10 11.06l3.72 3.72a.75.75 0 1 0 1.06-1.06L11.06 10l3.72-3.72a.75.75 0 0 0-1.06-1.06L10 8.94 6.28 5.22Z" />
            </svg>
        </button>
    </div>

    <!-- Scrollable Body -->
    <div class="flex-1 space-y-7 overflow-y-auto px-6 py-5">
        <!-- Quick Controls & Description -->
        <section class="space-y-3">
            <div class="flex flex-wrap items-center justify-between gap-3">
                <div class="flex flex-wrap items-center gap-3">
                    <div class="flex items-center gap-2">
                        <label for="drawer-status" class="text-xs font-medium text-zinc-500 dark:text-zinc-400">
                            Status
                        </label>
                        <select
                            id="drawer-status"
                            value={task.status}
                            onchange={(e) => onStatusChange(task, e.currentTarget.value as TaskStatus)}
                            class="rounded-lg border border-zinc-200 bg-zinc-50 px-2.5 py-1.5 text-xs font-medium text-zinc-800 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200"
                        >
                            <option value="todo">To Do</option>
                            <option value="in_progress">In Progress</option>
                            <option value="done">Done</option>
                        </select>
                    </div>

                    <div class="flex items-center gap-2">
                        <label for="drawer-assignee" class="text-xs font-medium text-zinc-500 dark:text-zinc-400">
                            Assignee
                        </label>
                        <select
                            id="drawer-assignee"
                            value={task.assignee_id ? String(task.assignee_id) : ''}
                            onchange={(e) => changeAssignee(e.currentTarget.value)}
                            class="rounded-lg border border-zinc-200 bg-zinc-50 px-2.5 py-1.5 text-xs font-medium text-zinc-800 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200"
                        >
                            <option value="">Unassigned</option>
                            {#each availableAssignees as person (person.id)}
                                <option value={String(person.id)}>{person.name}</option>
                            {/each}
                        </select>
                    </div>
                </div>

                <div class="flex items-center gap-2">
                    <button
                        type="button"
                        onclick={() => onEdit(task)}
                        class="rounded-lg border border-zinc-200 bg-white px-3 py-1.5 text-xs font-medium text-zinc-700 hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800"
                    >
                        Edit Task
                    </button>
                    <button
                        type="button"
                        onclick={() => onDelete(task)}
                        class="rounded-lg border border-rose-200 bg-rose-50 px-3 py-1.5 text-xs font-medium text-rose-700 hover:bg-rose-100 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300 dark:hover:bg-rose-950/80"
                    >
                        Delete Task
                    </button>
                </div>
            </div>

            <div class="rounded-xl border border-zinc-200/80 bg-zinc-50/70 p-3.5 text-sm text-zinc-700 dark:border-zinc-800 dark:bg-zinc-900/50 dark:text-zinc-300">
                {#if task.description}
                    <div class="space-y-1 break-words">{@html renderMarkdown(task.description)}</div>
                {:else}
                    <span class="text-zinc-400 dark:text-zinc-500">No description added for this task.</span>
                {/if}
            </div>

            {#if projectLabels.length > 0}
                <div class="space-y-2">
                    <p class="text-xs font-medium text-zinc-500 dark:text-zinc-400">Labels</p>
                    <div class="flex flex-wrap gap-1.5">
                        {#each projectLabels as label (label.id)}
                            {@const style = getProjectColorStyle(label.color)}
                            {@const active = taskLabels.some((l) => l.id === label.id)}
                            <button
                                type="button"
                                onclick={() => toggleTaskLabel(label.id)}
                                class={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-medium transition ${
                                    active
                                        ? `${style.badge} ring-1 ${style.ring}`
                                        : 'border-zinc-200 bg-white text-zinc-500 hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-400'
                                }`}
                            >
                                <span class={`h-1.5 w-1.5 rounded-full ${style.dot}`}></span>
                                <span>{label.name}</span>
                            </button>
                        {/each}
                    </div>
                </div>
            {/if}
        </section>

        <!-- Subtasks Checklist -->
        <section class="space-y-3">
            <div class="flex items-center justify-between">
                <h3 class="text-sm font-semibold tracking-tight text-zinc-900 dark:text-zinc-100">Subtasks</h3>
                <span class="text-xs font-medium text-zinc-500 tabular-nums dark:text-zinc-400">
                    {completedSubtasks} / {subtasks.length} completed
                </span>
            </div>

            {#if subtasks.length > 0}
                <div class="h-1.5 w-full overflow-hidden rounded-full bg-zinc-100 dark:bg-zinc-800">
                    <div
                        class="h-full rounded-full bg-emerald-500 transition-all duration-300"
                        style={`width: ${subtaskProgress}%`}
                    ></div>
                </div>

                <ul class="space-y-2">
                    {#each subtasks as subtask (subtask.id)}
                        <li class="flex items-center justify-between gap-3 rounded-xl border border-zinc-200 bg-white px-3.5 py-2.5 dark:border-zinc-800 dark:bg-[#191918]">
                            <label class="flex min-w-0 flex-1 cursor-pointer items-center gap-2.5">
                                <input
                                    type="checkbox"
                                    checked={subtask.completed}
                                    onchange={() => toggleSubtask(subtask)}
                                    class="h-4 w-4 rounded border-zinc-300 text-zinc-900 focus:ring-zinc-900 dark:border-zinc-700 dark:bg-zinc-900"
                                />
                                <span
                                    class={`truncate text-sm ${
                                        subtask.completed
                                            ? 'text-zinc-400 line-through dark:text-zinc-500'
                                            : 'text-zinc-800 dark:text-zinc-200'
                                    }`}
                                >
                                    {subtask.title}
                                </span>
                            </label>
                            <button
                                type="button"
                                onclick={() => deleteSubtask(subtask)}
                                aria-label={`Delete subtask ${subtask.title}`}
                                class="rounded-md p-1 text-zinc-400 hover:bg-zinc-100 hover:text-rose-600 dark:hover:bg-zinc-800 dark:hover:text-rose-400"
                            >
                                <svg class="h-4 w-4" viewBox="0 0 20 20" fill="currentColor">
                                    <path d="M6.28 5.22a.75.75 0 0 0-1.06 1.06L8.94 10l-3.72 3.72a.75.75 0 1 0 1.06 1.06L10 11.06l3.72 3.72a.75.75 0 1 0 1.06-1.06L11.06 10l3.72-3.72a.75.75 0 0 0-1.06-1.06L10 8.94 6.28 5.22Z" />
                                </svg>
                            </button>
                        </li>
                    {/each}
                </ul>
            {:else}
                <p class="text-xs text-zinc-500 dark:text-zinc-400">No subtasks yet. Break this task into steps below.</p>
            {/if}

            <Form
                action={`/tasks/${task.id}/subtasks`}
                method="post"
                resetOnSuccess
                options={{ preserveScroll: true, preserveState: true }}
                class="space-y-1.5"
            >
                {#snippet children({ errors, processing })}
                    <div class="flex gap-2">
                        <input
                            type="text"
                            name="title"
                            required
                            placeholder="Add a checklist item..."
                            class="flex-1 rounded-lg border border-zinc-300 bg-white px-3 py-1.5 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                        />
                        <button
                            type="submit"
                            disabled={processing}
                            class="rounded-lg bg-zinc-900 px-3.5 py-1.5 text-xs font-medium text-white hover:bg-zinc-800 disabled:opacity-60 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-white"
                        >
                            {processing ? 'Adding...' : 'Add'}
                        </button>
                    </div>
                    {#if errors.title}
                        <p class="text-xs text-rose-600 dark:text-rose-400">{errors.title}</p>
                    {/if}
                {/snippet}
            </Form>
        </section>

        <!-- Attachments -->
        <section class="space-y-3 border-t border-zinc-200 pt-5 dark:border-zinc-800">
            <div class="flex items-center justify-between">
                <h3 class="text-sm font-semibold tracking-tight text-zinc-900 dark:text-zinc-100">Attachments</h3>
                <span class="text-xs text-zinc-500 tabular-nums dark:text-zinc-400">
                    {attachments.length} {attachments.length === 1 ? 'file' : 'files'}
                </span>
            </div>

            {#if attachments.length > 0}
                <ul class="space-y-2">
                    {#each attachments as att (att.id)}
                        <li class="flex items-center justify-between gap-3 rounded-xl border border-zinc-200 bg-white px-3.5 py-2.5 dark:border-zinc-800 dark:bg-[#191918]">
                            <div class="min-w-0 flex-1">
                                <p class="truncate text-sm font-medium text-zinc-900 dark:text-zinc-100">{att.name}</p>
                                <p class="text-[11px] text-zinc-500 dark:text-zinc-400">
                                    {formatFileSize(att.size)} · {att.mime_type}
                                </p>
                            </div>
                            <div class="flex shrink-0 items-center gap-1.5">
                                <a
                                    href={`/tasks/${task.id}/attachments/${att.id}`}
                                    download={att.name}
                                    class="rounded-md border border-zinc-200 bg-zinc-50 px-2.5 py-1 text-xs font-medium text-zinc-700 hover:bg-zinc-100 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800"
                                >
                                    Download
                                </a>
                                <button
                                    type="button"
                                    onclick={() => deleteAttachment(att)}
                                    class="rounded-md px-2 py-1 text-xs font-medium text-rose-600 hover:bg-rose-50 dark:text-rose-400 dark:hover:bg-rose-950/50"
                                >
                                    Delete
                                </button>
                            </div>
                        </li>
                    {/each}
                </ul>
            {:else}
                <p class="text-xs text-zinc-500 dark:text-zinc-400">No files attached yet (up to 10 MB per file).</p>
            {/if}

            <Form
                action={`/tasks/${task.id}/attachments`}
                method="post"
                resetOnSuccess
                options={{ preserveScroll: true, preserveState: true }}
                class="space-y-1.5"
            >
                {#snippet children({ errors, processing })}
                    <div class="flex flex-col gap-2 sm:flex-row sm:items-center">
                        <input
                            type="file"
                            name="file"
                            required
                            class="flex-1 text-xs text-zinc-600 file:mr-3 file:rounded-lg file:border file:border-zinc-300 file:bg-white file:px-3 file:py-1.5 file:text-xs file:font-medium file:text-zinc-700 hover:file:bg-zinc-50 dark:text-zinc-400 dark:file:border-zinc-700 dark:file:bg-zinc-900 dark:file:text-zinc-200"
                        />
                        <button
                            type="submit"
                            disabled={processing}
                            class="rounded-lg border border-zinc-300 bg-zinc-50 px-3.5 py-1.5 text-xs font-medium text-zinc-800 hover:bg-zinc-100 disabled:opacity-60 dark:border-zinc-700 dark:bg-zinc-800 dark:text-zinc-200 dark:hover:bg-zinc-700"
                        >
                            {processing ? 'Uploading...' : 'Upload'}
                        </button>
                    </div>
                    {#if errors.file}
                        <p class="text-xs text-rose-600 dark:text-rose-400">{errors.file}</p>
                    {/if}
                {/snippet}
            </Form>
        </section>

        <!-- Time Tracking -->
        <section class="space-y-3 border-t border-zinc-200 pt-5 dark:border-zinc-800">
            <div class="flex items-center justify-between gap-2">
                <h3 class="text-sm font-semibold tracking-tight text-zinc-900 dark:text-zinc-100">
                    Time Tracking
                </h3>
                <span class="rounded-full bg-zinc-100 px-2 py-0.5 font-mono text-[11px] font-medium text-zinc-700 tabular-nums dark:bg-zinc-800 dark:text-zinc-300">
                    Total {formatLogged(totalLoggedSeconds + liveElapsedSeconds)}
                </span>
            </div>

            <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-zinc-200 bg-zinc-50/70 p-3 dark:border-zinc-800 dark:bg-zinc-900/50">
                {#if activeMyTimer}
                    <div class="flex items-center gap-2">
                        <span class="h-2 w-2 animate-pulse rounded-full bg-rose-500"></span>
                        <span class="font-mono text-sm font-semibold text-zinc-900 tabular-nums dark:text-zinc-100">
                            {formatTimer(liveElapsedSeconds)}
                        </span>
                    </div>
                    <button
                        type="button"
                        disabled={timeBusy}
                        onclick={stopTimer}
                        class="rounded-lg bg-rose-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-rose-500 disabled:opacity-50"
                    >
                        Stop Timer
                    </button>
                {:else}
                    <span class="text-xs text-zinc-500 dark:text-zinc-400">
                        Track live focus time on this task.
                    </span>
                    <button
                        type="button"
                        disabled={timeBusy}
                        onclick={startTimer}
                        class="rounded-lg bg-indigo-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-indigo-500 disabled:opacity-50"
                    >
                        Start Timer
                    </button>
                {/if}
            </div>

            <form onsubmit={logManualTime} class="flex flex-wrap items-center gap-2">
                <input
                    type="number"
                    min="1"
                    max="1440"
                    required
                    bind:value={manualMinutes}
                    aria-label="Minutes"
                    placeholder="Min"
                    class="w-20 rounded-lg border border-zinc-300 bg-white px-2.5 py-1.5 text-xs text-zinc-900 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                />
                <input
                    type="text"
                    bind:value={manualNote}
                    aria-label="Work log note"
                    placeholder="Optional note..."
                    class="min-w-0 flex-1 rounded-lg border border-zinc-300 bg-white px-2.5 py-1.5 text-xs text-zinc-900 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                />
                <button
                    type="submit"
                    disabled={timeBusy}
                    class="rounded-lg border border-zinc-300 bg-white px-3 py-1.5 text-xs font-medium text-zinc-800 hover:bg-zinc-50 disabled:opacity-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800"
                >
                    Log time
                </button>
            </form>

            {#if timeEntries.length > 0}
                <ul class="space-y-1.5">
                    {#each timeEntries as entry (entry.id)}
                        <li class="flex items-center justify-between gap-2 rounded-lg border border-zinc-200/80 px-3 py-2 text-xs dark:border-zinc-800">
                            <div class="min-w-0">
                                <div class="flex flex-wrap items-center gap-1.5">
                                    <span class="font-mono font-semibold text-zinc-900 dark:text-zinc-100">
                                        {entry.ended_at ? formatLogged(entry.duration_seconds) : 'Running...'}
                                    </span>
                                    <span class="text-zinc-400">· {entry.user?.name ?? 'Member'}</span>
                                </div>
                                {#if entry.note}
                                    <p class="truncate text-[11px] text-zinc-500 dark:text-zinc-400">{entry.note}</p>
                                {/if}
                            </div>
                            <button
                                type="button"
                                onclick={() => deleteTimeEntry(entry.id)}
                                class="rounded px-1.5 py-0.5 text-[11px] text-zinc-400 hover:bg-zinc-100 hover:text-rose-600 dark:hover:bg-zinc-800 dark:hover:text-rose-400"
                            >
                                Delete
                            </button>
                        </li>
                    {/each}
                </ul>
            {/if}
        </section>

        <!-- Comments -->
        <section class="space-y-3 border-t border-zinc-200 pt-5 dark:border-zinc-800">
            <div class="flex items-center justify-between">
                <h3 class="text-sm font-semibold tracking-tight text-zinc-900 dark:text-zinc-100">Comments</h3>
                <span class="text-xs text-zinc-500 tabular-nums dark:text-zinc-400">
                    {comments.length} {comments.length === 1 ? 'comment' : 'comments'}
                </span>
            </div>

            <Form
                action={`/tasks/${task.id}/comments`}
                method="post"
                resetOnSuccess
                onSuccess={() => {
                    commentDraft = '';
                    mentionQuery = null;
                }}
                options={{ preserveScroll: true, preserveState: true }}
                class="relative space-y-2"
            >
                {#snippet children({ errors, processing })}
                    <textarea
                        bind:this={commentTextarea}
                        value={commentDraft}
                        oninput={handleCommentInput}
                        name="body"
                        rows={2}
                        required
                        placeholder="Write a comment... Supports Markdown & @mentions"
                        class="w-full rounded-xl border border-zinc-300 bg-white px-3.5 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                    ></textarea>
                    {#if filteredMentions.length > 0}
                        <div
                            role="listbox"
                            aria-label="Mention collaborator"
                            class="absolute right-0 left-0 z-20 rounded-xl border border-zinc-200 bg-white p-1 shadow-lg dark:border-zinc-700 dark:bg-zinc-900"
                        >
                            {#each filteredMentions as cand (cand.id)}
                                <button
                                    type="button"
                                    role="option"
                                    aria-selected={false}
                                    onclick={() => insertMention(cand.handle)}
                                    class="flex w-full items-center justify-between rounded-lg px-3 py-1.5 text-left text-xs transition hover:bg-indigo-50 dark:hover:bg-indigo-500/15"
                                >
                                    <span class="font-medium text-zinc-900 dark:text-zinc-100">{cand.name}</span>
                                    <span class="font-mono text-indigo-600 dark:text-indigo-400">@{cand.handle}</span>
                                </button>
                            {/each}
                        </div>
                    {/if}
                    {#if errors.body}
                        <p class="text-xs text-rose-600 dark:text-rose-400">{errors.body}</p>
                    {/if}
                    <div class="flex items-center justify-between gap-2">
                        <span class="text-[11px] text-zinc-400 dark:text-zinc-500">
                            Markdown enabled · Type <code class="font-mono">@</code> to mention
                        </span>
                        <button
                            type="submit"
                            disabled={processing}
                            class="rounded-lg bg-zinc-900 px-3.5 py-1.5 text-xs font-medium text-white hover:bg-zinc-800 disabled:opacity-60 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-white"
                        >
                            {processing ? 'Posting...' : 'Post comment'}
                        </button>
                    </div>
                {/snippet}
            </Form>

            {#if comments.length > 0}
                <ul class="space-y-2.5 pt-1">
                    {#each comments as comment (comment.id)}
                        <li class="rounded-xl border border-zinc-200 bg-white p-3.5 dark:border-zinc-800 dark:bg-[#191918]">
                            <div class="mb-1.5 flex items-center justify-between gap-2">
                                <div class="flex items-center gap-2">
                                    <span class="flex h-6 w-6 items-center justify-center rounded-full bg-zinc-900 text-[10px] font-semibold text-white dark:bg-zinc-100 dark:text-zinc-900">
                                        {authorInitials(comment.user?.name)}
                                    </span>
                                    <span class="text-xs font-semibold text-zinc-900 dark:text-zinc-100">
                                        {comment.user?.name ?? 'Workspace Member'}
                                    </span>
                                    <span class="text-[11px] text-zinc-400 dark:text-zinc-500">
                                        {formatTimestamp(comment.created_at)}
                                    </span>
                                </div>
                                <button
                                    type="button"
                                    onclick={() => deleteComment(comment)}
                                    class="rounded-md px-1.5 py-0.5 text-[11px] font-medium text-zinc-400 hover:bg-zinc-100 hover:text-rose-600 dark:hover:bg-zinc-800 dark:hover:text-rose-400"
                                >
                                    Delete
                                </button>
                            </div>
                            <div class="break-words text-sm text-zinc-700 dark:text-zinc-300">
                                {@html renderMarkdown(comment.body)}
                            </div>
                        </li>
                    {/each}
                </ul>
            {/if}
        </section>
    </div>
</aside>
