<script lang="ts">
    import { router } from '@inertiajs/svelte';
    import AppLayout from '@/layouts/AppLayout.svelte';
    import { getProjectColorStyle } from '@/lib/projectColors';
    import type { Project, ProjectColor, RecurrenceRule, TaskPriority, WorkspaceTemplate } from '@/types';

    interface Props {
        templates: WorkspaceTemplate[];
        projects: Project[];
        colors: ProjectColor[];
    }

    let { templates = [], projects = [], colors = [] }: Props = $props();

    let kind = $state<'task' | 'project'>('task');
    let name = $state('');
    let description = $state('');
    let color = $state<ProjectColor>('indigo');
    let priority = $state<TaskPriority>('medium');
    let recurrenceRule = $state<'' | RecurrenceRule>('');
    let subtasksText = $state('');
    let starterTasksText = $state('');
    let creating = $state(false);
    let formErrors = $state<Record<string, string>>({});

    let applyProjectId = $state<Record<number, string>>({});
    let applyDueDate = $state<Record<number, string>>({});
    let busyId = $state<number | null>(null);

    function createTemplate(event: SubmitEvent) {
        event.preventDefault();
        creating = true;
        formErrors = {};

        const subtasks = subtasksText
            .split('\n')
            .map((line) => line.trim())
            .filter(Boolean);

        const tasks = starterTasksText
            .split('\n')
            .map((line) => line.trim())
            .filter(Boolean)
            .map((line) => {
                const [title, ...rest] = line.split('|');
                return {
                    title: title.trim(),
                    priority: 'medium',
                    subtasks: rest
                        .join('|')
                        .split(',')
                        .map((s) => s.trim())
                        .filter(Boolean),
                };
            });

        router.post(
            '/templates',
            {
                kind,
                name,
                description: description.trim() || null,
                color,
                priority,
                recurrence_rule: recurrenceRule || null,
                subtasks: kind === 'task' ? subtasks : [],
                tasks: kind === 'project' ? tasks : [],
            },
            {
                preserveScroll: true,
                onSuccess: () => {
                    name = '';
                    description = '';
                    recurrenceRule = '';
                    subtasksText = '';
                    starterTasksText = '';
                },
                onError: (errs) => {
                    formErrors = errs;
                },
                onFinish: () => {
                    creating = false;
                },
            },
        );
    }

    function applyTemplate(tpl: WorkspaceTemplate) {
        busyId = tpl.id;
        const projVal = applyProjectId[tpl.id];
        router.post(
            `/templates/${tpl.id}/apply`,
            {
                project_id: tpl.kind === 'task' && projVal ? Number(projVal) : null,
                due_date: tpl.kind === 'task' && applyDueDate[tpl.id] ? applyDueDate[tpl.id] : null,
            },
            {
                onFinish: () => {
                    busyId = null;
                },
            },
        );
    }

    function deleteTemplate(tpl: WorkspaceTemplate) {
        if (!window.confirm(`Delete template "${tpl.name}"?`)) return;
        busyId = tpl.id;
        router.delete(`/templates/${tpl.id}`, {
            preserveScroll: true,
            onFinish: () => {
                busyId = null;
            },
        });
    }
</script>

<AppLayout
    title="Templates"
    description="Reusable task checklists and starter project blueprints"
>
    <div class="grid gap-6 lg:grid-cols-3">
        <!-- Create Template Form -->
        <section class="rounded-2xl border border-zinc-200 bg-white p-6 lg:col-span-1 dark:border-zinc-800 dark:bg-[#141413]">
            <h2 class="text-base font-semibold tracking-tight">New Template</h2>
            <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                Save repeatable workflows as one-click task or project blueprints.
            </p>

            <form onsubmit={createTemplate} class="mt-5 space-y-4">
                <div class="grid grid-cols-2 gap-2">
                    <button
                        type="button"
                        onclick={() => (kind = 'task')}
                        class={`rounded-lg border px-3 py-2 text-xs font-medium transition ${
                            kind === 'task'
                                ? 'border-indigo-500 bg-indigo-50 text-indigo-700 dark:border-indigo-400 dark:bg-indigo-950/40 dark:text-indigo-200'
                                : 'border-zinc-200 bg-white text-zinc-600 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-400'
                        }`}
                    >
                        Task Template
                    </button>
                    <button
                        type="button"
                        onclick={() => (kind = 'project')}
                        class={`rounded-lg border px-3 py-2 text-xs font-medium transition ${
                            kind === 'project'
                                ? 'border-indigo-500 bg-indigo-50 text-indigo-700 dark:border-indigo-400 dark:bg-indigo-950/40 dark:text-indigo-200'
                                : 'border-zinc-200 bg-white text-zinc-600 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-400'
                        }`}
                    >
                        Project Blueprint
                    </button>
                </div>

                <div>
                    <label for="tpl-name" class="mb-1 block text-xs font-medium text-zinc-700 dark:text-zinc-300">
                        Template name
                    </label>
                    <input
                        id="tpl-name"
                        type="text"
                        required
                        bind:value={name}
                        placeholder={kind === 'task' ? 'Weekly Release Checklist' : 'Product Launch Blueprint'}
                        class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                    />
                    {#if formErrors.name}
                        <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{formErrors.name}</p>
                    {/if}
                </div>

                <div>
                    <label for="tpl-desc" class="mb-1 block text-xs font-medium text-zinc-700 dark:text-zinc-300">
                        Description (Markdown)
                    </label>
                    <textarea
                        id="tpl-desc"
                        rows={2}
                        bind:value={description}
                        placeholder="Optional instructions or notes..."
                        class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                    ></textarea>
                </div>

                {#if kind === 'task'}
                    <div class="grid grid-cols-2 gap-3">
                        <div>
                            <label for="tpl-priority" class="mb-1 block text-xs font-medium text-zinc-700 dark:text-zinc-300">
                                Priority
                            </label>
                            <select
                                id="tpl-priority"
                                bind:value={priority}
                                class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                            >
                                <option value="low">Low</option>
                                <option value="medium">Medium</option>
                                <option value="high">High</option>
                            </select>
                        </div>

                        <div>
                            <label for="tpl-recurrence" class="mb-1 block text-xs font-medium text-zinc-700 dark:text-zinc-300">
                                Repeat
                            </label>
                            <select
                                id="tpl-recurrence"
                                bind:value={recurrenceRule}
                                class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                            >
                                <option value="">None</option>
                                <option value="daily">Daily</option>
                                <option value="weekly">Weekly</option>
                                <option value="monthly">Monthly</option>
                            </select>
                        </div>
                    </div>

                    <div>
                        <label for="tpl-subtasks" class="mb-1 block text-xs font-medium text-zinc-700 dark:text-zinc-300">
                            Checklist subtasks (one per line)
                        </label>
                        <textarea
                            id="tpl-subtasks"
                            rows={4}
                            bind:value={subtasksText}
                            placeholder={'Run regression tests\nUpdate CHANGELOG.md\nPublish release tag'}
                            class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 font-mono text-xs text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                        ></textarea>
                    </div>
                {:else}
                    <div>
                        <label for="tpl-color" class="mb-1 block text-xs font-medium text-zinc-700 dark:text-zinc-300">
                            Project Color
                        </label>
                        <select
                            id="tpl-color"
                            bind:value={color}
                            class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm capitalize text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                        >
                            {#each colors as c (c)}
                                <option value={c}>{c}</option>
                            {/each}
                        </select>
                    </div>

                    <div>
                        <label for="tpl-tasks" class="mb-1 block text-xs font-medium text-zinc-700 dark:text-zinc-300">
                            Starter tasks (one per line, optional <code>| sub1, sub2</code>)
                        </label>
                        <textarea
                            id="tpl-tasks"
                            rows={4}
                            bind:value={starterTasksText}
                            placeholder={'Kickoff brief | Goals, Timeline\nDesign review\nLaunch announcement'}
                            class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 font-mono text-xs text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                        ></textarea>
                    </div>
                {/if}

                <button
                    type="submit"
                    disabled={creating}
                    class="w-full rounded-xl bg-indigo-600 px-4 py-2 text-sm font-medium text-white shadow-xs transition hover:bg-indigo-500 disabled:opacity-60"
                >
                    {creating ? 'Saving...' : 'Save Template'}
                </button>
            </form>
        </section>

        <!-- Saved Templates -->
        <section class="rounded-2xl border border-zinc-200 bg-white p-6 lg:col-span-2 dark:border-zinc-800 dark:bg-[#141413]">
            <div class="mb-4 flex items-center justify-between">
                <div>
                    <h2 class="text-base font-semibold tracking-tight">Saved Templates</h2>
                    <p class="text-xs text-zinc-500 dark:text-zinc-400">
                        Apply any template to instantiate tasks or scaffold a complete project in one click.
                    </p>
                </div>
                <span class="text-xs font-medium text-zinc-500 tabular-nums">{templates.length} saved</span>
            </div>

            {#if templates.length === 0}
                <div class="rounded-xl border border-dashed border-zinc-200 py-12 text-center dark:border-zinc-800">
                    <p class="text-sm font-medium text-zinc-700 dark:text-zinc-300">No templates yet</p>
                    <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                        Create a task checklist or project blueprint on the left to reuse it anytime.
                    </p>
                </div>
            {:else}
                <div class="space-y-3">
                    {#each templates as tpl (tpl.id)}
                        {@const style = getProjectColorStyle(tpl.color)}
                        <div class="rounded-xl border border-zinc-200/90 p-4 dark:border-zinc-800">
                            <div class="flex flex-wrap items-start justify-between gap-3">
                                <div class="min-w-0 flex-1">
                                    <div class="flex flex-wrap items-center gap-2">
                                        <span class="text-sm font-semibold text-zinc-900 dark:text-zinc-100">
                                            {tpl.name}
                                        </span>
                                        <span
                                            class={`rounded-full border px-2 py-0.5 text-[10px] font-medium uppercase ${
                                                tpl.kind === 'project'
                                                    ? style.badge
                                                    : 'border-indigo-200 bg-indigo-50 text-indigo-700 dark:border-indigo-500/30 dark:bg-indigo-500/15 dark:text-indigo-300'
                                            }`}
                                        >
                                            {tpl.kind}
                                        </span>
                                        {#if tpl.recurrence_rule}
                                            <span class="rounded-full border border-emerald-200 bg-emerald-50 px-2 py-0.5 text-[10px] font-medium capitalize text-emerald-700 dark:border-emerald-900/60 dark:bg-emerald-950/50 dark:text-emerald-300">
                                                ↻ {tpl.recurrence_rule}
                                            </span>
                                        {/if}
                                    </div>
                                    {#if tpl.description}
                                        <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">{tpl.description}</p>
                                    {/if}
                                    <p class="mt-2 text-[11px] text-zinc-500 dark:text-zinc-400">
                                        {#if tpl.kind === 'task'}
                                            Priority: <span class="capitalize font-medium">{tpl.priority}</span> · {tpl.subtasks.length} subtask(s)
                                        {:else}
                                            {tpl.tasks.length} starter task(s)
                                        {/if}
                                    </p>
                                </div>

                                <button
                                    type="button"
                                    disabled={busyId === tpl.id}
                                    onclick={() => deleteTemplate(tpl)}
                                    class="rounded-lg border border-rose-200 bg-rose-50 px-2.5 py-1 text-xs font-medium text-rose-700 hover:bg-rose-100 disabled:opacity-50 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300"
                                >
                                    Delete
                                </button>
                            </div>

                            <div class="mt-3 flex flex-wrap items-center gap-2 border-t border-zinc-100 pt-3 dark:border-zinc-800">
                                {#if tpl.kind === 'task'}
                                    <select
                                        aria-label="Target project"
                                        value={applyProjectId[tpl.id] ?? ''}
                                        onchange={(e) => {
                                            applyProjectId = { ...applyProjectId, [tpl.id]: e.currentTarget.value };
                                        }}
                                        class="rounded-lg border border-zinc-300 bg-white px-2.5 py-1.5 text-xs text-zinc-900 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                                    >
                                        <option value="">Uncategorized</option>
                                        {#each projects as p (p.id)}
                                            <option value={String(p.id)}>{p.name}</option>
                                        {/each}
                                    </select>
                                    <input
                                        type="date"
                                        aria-label="Due date"
                                        value={applyDueDate[tpl.id] ?? ''}
                                        onchange={(e) => {
                                            applyDueDate = { ...applyDueDate, [tpl.id]: e.currentTarget.value };
                                        }}
                                        class="rounded-lg border border-zinc-300 bg-white px-2.5 py-1.5 text-xs text-zinc-900 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                                    />
                                {/if}
                                <button
                                    type="button"
                                    disabled={busyId === tpl.id}
                                    onclick={() => applyTemplate(tpl)}
                                    class="rounded-lg bg-zinc-900 px-3 py-1.5 text-xs font-medium text-white transition hover:bg-zinc-800 disabled:opacity-50 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-white"
                                >
                                    {busyId === tpl.id
                                        ? 'Applying...'
                                        : tpl.kind === 'task'
                                          ? 'Create Task'
                                          : 'Scaffold Project'}
                                </button>
                            </div>
                        </div>
                    {/each}
                </div>
            {/if}
        </section>
    </div>
</AppLayout>
