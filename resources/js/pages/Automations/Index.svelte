<script lang="ts">
    import { router, usePage } from '@inertiajs/svelte';
    import AppLayout from '@/layouts/AppLayout.svelte';
    import { getProjectColorStyle } from '@/lib/projectColors';
    import type { Project, SharedProps, WorkflowRunSummary, WorkspaceExport } from '@/types';

    interface Props {
        exports: WorkspaceExport[];
        runs: WorkflowRunSummary[];
        projects: Project[];
    }

    let { exports: exportList = [], runs = [], projects = [] }: Props = $props();
    const page = usePage<SharedProps>();
    const sprintRolloverEnabled = $derived(page.props.features?.sprint_rollover !== false);

    let exportFormat = $state<'csv' | 'json'>('csv');
    let exportProjectId = $state('');
    let startingExport = $state(false);

    let rolloverProjectId = $state('');
    let shiftDays = $state('7');
    let startingRollover = $state(false);
    let busyRunId = $state<string | null>(null);

    $effect(() => {
        if (!rolloverProjectId && projects.length > 0) {
            rolloverProjectId = String(projects[0].id);
        }
    });

    function startExport(event: SubmitEvent) {
        event.preventDefault();
        startingExport = true;
        router.post(
            '/exports',
            {
                format: exportFormat,
                project_id: exportProjectId ? Number(exportProjectId) : null,
            },
            {
                preserveScroll: true,
                onFinish: () => {
                    startingExport = false;
                },
            },
        );
    }

    function startRollover(event: SubmitEvent) {
        event.preventDefault();
        if (!rolloverProjectId) return;
        startingRollover = true;
        router.post(
            `/projects/${rolloverProjectId}/rollover`,
            {
                shift_days: Number(shiftDays),
            },
            {
                preserveScroll: true,
                onFinish: () => {
                    startingRollover = false;
                },
            },
        );
    }

    function retryRun(runId: string) {
        busyRunId = runId;
        router.post(
            `/automations/runs/${runId}/retry`,
            {},
            {
                preserveScroll: true,
                onFinish: () => {
                    busyRunId = null;
                },
            },
        );
    }

    function cancelRun(runId: string) {
        busyRunId = runId;
        router.post(
            `/automations/runs/${runId}/cancel`,
            {},
            {
                preserveScroll: true,
                onFinish: () => {
                    busyRunId = null;
                },
            },
        );
    }

    function statusBadge(status: string): string {
        switch (status.toLowerCase()) {
            case 'completed':
                return 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-900/60 dark:bg-emerald-950/50 dark:text-emerald-300';
            case 'failed':
                return 'border-rose-200 bg-rose-50 text-rose-700 dark:border-rose-900/60 dark:bg-rose-950/50 dark:text-rose-300';
            case 'cancelled':
                return 'border-zinc-200 bg-zinc-100 text-zinc-600 dark:border-zinc-700 dark:bg-zinc-800 dark:text-zinc-400';
            default:
                return 'border-indigo-200 bg-indigo-50 text-indigo-700 dark:border-indigo-500/30 dark:bg-indigo-500/15 dark:text-indigo-300';
        }
    }

    function formatDate(iso?: string | null): string {
        if (!iso) return '—';
        return new Date(iso).toLocaleString('en-US', {
            month: 'short',
            day: 'numeric',
            hour: '2-digit',
            minute: '2-digit',
        });
    }
</script>

<AppLayout
    title="Automations & Exports"
    description="Durable multi-step workflows for workspace exports and overdue sprint rollovers"
>
    <div class="grid gap-6 lg:grid-cols-2">
        <!-- Workspace Export Workflow -->
        <section class="rounded-2xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#141413]">
            <div class="mb-4">
                <h2 class="text-base font-semibold tracking-tight">Workspace Export Workflow</h2>
                <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                    Runs asynchronously as a durable workflow: gathers tasks, labels &amp; subtasks, writes a private CSV/JSON file, and notifies you when ready.
                </p>
            </div>

            <form onsubmit={startExport} class="space-y-4">
                <div class="grid gap-3 sm:grid-cols-2">
                    <div>
                        <label
                            for="export-scope"
                            class="mb-1.5 block text-xs font-medium text-zinc-700 dark:text-zinc-300"
                        >
                            Scope
                        </label>
                        <select
                            id="export-scope"
                            bind:value={exportProjectId}
                            class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                        >
                            <option value="">All Accessible Tasks</option>
                            {#each projects as proj (proj.id)}
                                <option value={String(proj.id)}>{proj.name}</option>
                            {/each}
                        </select>
                    </div>

                    <div>
                        <label
                            for="export-format"
                            class="mb-1.5 block text-xs font-medium text-zinc-700 dark:text-zinc-300"
                        >
                            Format
                        </label>
                        <select
                            id="export-format"
                            bind:value={exportFormat}
                            class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                        >
                            <option value="csv">CSV Spreadsheet (.csv)</option>
                            <option value="json">Structured JSON (.json)</option>
                        </select>
                    </div>
                </div>

                <button
                    type="submit"
                    disabled={startingExport}
                    class="rounded-xl bg-indigo-600 px-4 py-2 text-sm font-medium text-white shadow-xs transition hover:bg-indigo-500 disabled:opacity-60"
                >
                    {startingExport ? 'Starting export...' : 'Start Export Workflow'}
                </button>
            </form>
        </section>

        <!-- Sprint Rollover Workflow -->
        <section class="rounded-2xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#141413]">
            <div class="mb-4">
                <h2 class="text-base font-semibold tracking-tight">Sprint Rollover Automation</h2>
                <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                    Automatically carries unfinished overdue tasks in a project forward to the next sprint window and notifies collaborators.
                </p>
            </div>

            {#if !sprintRolloverEnabled}
                <p class="rounded-xl border border-dashed border-zinc-200 py-8 text-center text-xs text-zinc-500 dark:border-zinc-800">
                    Sprint Rollover Workflow is disabled in your Feature Flags. Enable it under Settings to run rollovers.
                </p>
            {:else if projects.length === 0}
                <p class="rounded-xl border border-dashed border-zinc-200 py-8 text-center text-xs text-zinc-500 dark:border-zinc-800">
                    Create a project first to run sprint rollovers.
                </p>
            {:else}
                <form onsubmit={startRollover} class="space-y-4">
                    <div class="grid gap-3 sm:grid-cols-2">
                        <div>
                            <label
                                for="rollover-project"
                                class="mb-1.5 block text-xs font-medium text-zinc-700 dark:text-zinc-300"
                            >
                                Project
                            </label>
                            <select
                                id="rollover-project"
                                bind:value={rolloverProjectId}
                                class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                            >
                                {#each projects as proj (proj.id)}
                                    <option value={String(proj.id)}>{proj.name}</option>
                                {/each}
                            </select>
                        </div>

                        <div>
                            <label
                                for="rollover-days"
                                class="mb-1.5 block text-xs font-medium text-zinc-700 dark:text-zinc-300"
                            >
                                Reschedule overdue tasks by
                            </label>
                            <select
                                id="rollover-days"
                                bind:value={shiftDays}
                                class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                            >
                                <option value="3">+3 days</option>
                                <option value="7">+7 days (1 sprint week)</option>
                                <option value="14">+14 days (2 weeks)</option>
                            </select>
                        </div>
                    </div>

                    <button
                        type="submit"
                        disabled={startingRollover}
                        class="rounded-xl bg-zinc-900 px-4 py-2 text-sm font-medium text-white shadow-xs transition hover:bg-zinc-800 disabled:opacity-60 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-white"
                    >
                        {startingRollover ? 'Queueing rollover...' : 'Run Sprint Rollover'}
                    </button>
                </form>
            {/if}
        </section>
    </div>

    <!-- Exports History -->
    <section class="mt-6 rounded-2xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#141413]">
        <div class="mb-4 flex items-center justify-between">
            <div>
                <h2 class="text-base font-semibold tracking-tight">Generated Exports</h2>
                <p class="text-xs text-zinc-500 dark:text-zinc-400">Stored securely on private disk storage.</p>
            </div>
            <span class="text-xs font-medium text-zinc-500 tabular-nums">{exportList.length} files</span>
        </div>

        {#if exportList.length === 0}
            <p class="rounded-xl border border-dashed border-zinc-200 py-8 text-center text-xs text-zinc-500 dark:border-zinc-800">
                No exports generated yet. Trigger a CSV or JSON export above.
            </p>
        {:else}
            <div class="space-y-2">
                {#each exportList as exp (exp.id)}
                    {@const projStyle = exp.project ? getProjectColorStyle(exp.project.color) : null}
                    <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-zinc-200/80 px-4 py-3 dark:border-zinc-800">
                        <div class="min-w-0">
                            <div class="flex flex-wrap items-center gap-2">
                                <span class="font-mono text-xs font-semibold uppercase text-zinc-700 dark:text-zinc-200">
                                    {exp.format}
                                </span>
                                <span class={`rounded-full border px-2 py-0.5 text-[11px] font-medium capitalize ${statusBadge(exp.status)}`}>
                                    {exp.status}
                                </span>
                                {#if exp.project && projStyle}
                                    <span class={`rounded-full border px-2 py-0.5 text-[11px] font-medium ${projStyle.badge}`}>
                                        {exp.project.name}
                                    </span>
                                {:else}
                                    <span class="text-xs text-zinc-500">All Projects</span>
                                {/if}
                                <span class="text-xs text-zinc-500 tabular-nums">{exp.task_count} tasks</span>
                            </div>
                            <p class="mt-1 truncate text-xs text-zinc-500 dark:text-zinc-400">
                                {exp.file_name || 'Preparing export file...'} · Created {formatDate(exp.created_at)}
                            </p>
                        </div>

                        {#if exp.status === 'completed'}
                            <a
                                href={`/exports/${exp.id}`}
                                class="inline-flex items-center gap-1.5 rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-1.5 text-xs font-medium text-emerald-700 transition hover:bg-emerald-100 dark:border-emerald-900/60 dark:bg-emerald-950/50 dark:text-emerald-300"
                            >
                                Download
                            </a>
                        {/if}
                    </div>
                {/each}
            </div>
        {/if}
    </section>

    <!-- Durable Workflow Runs Monitor -->
    <section class="mt-6 rounded-2xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#141413]">
        <div class="mb-4 flex items-center justify-between">
            <div>
                <h2 class="text-base font-semibold tracking-tight">Workflow Execution History</h2>
                <p class="text-xs text-zinc-500 dark:text-zinc-400">
                    Backed by Laravel for Go durable workflows with automatic recovery &amp; step replay.
                </p>
            </div>
            <span class="text-xs font-medium text-zinc-500 tabular-nums">{runs.length} runs</span>
        </div>

        {#if runs.length === 0}
            <p class="rounded-xl border border-dashed border-zinc-200 py-8 text-center text-xs text-zinc-500 dark:border-zinc-800">
                No workflow runs recorded yet.
            </p>
        {:else}
            <div class="space-y-2">
                {#each runs as run (run.id)}
                    <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-zinc-200/80 px-4 py-3 dark:border-zinc-800">
                        <div class="min-w-0">
                            <div class="flex flex-wrap items-center gap-2">
                                <span class="font-mono text-xs font-semibold text-zinc-900 dark:text-zinc-100">
                                    {run.workflow}
                                </span>
                                <span class={`rounded-full border px-2 py-0.5 text-[11px] font-medium capitalize ${statusBadge(run.status)}`}>
                                    {run.status}
                                </span>
                                {#if run.attributes?.stage}
                                    <span class="rounded bg-zinc-100 px-1.5 py-0.5 font-mono text-[10px] text-zinc-600 dark:bg-zinc-800 dark:text-zinc-300">
                                        stage: {run.attributes.stage}
                                    </span>
                                {/if}
                                {#if run.attributes?.project}
                                    <span class="text-xs text-zinc-600 dark:text-zinc-300">· {run.attributes.project}</span>
                                {/if}
                            </div>
                            <p class="mt-1 font-mono text-[11px] text-zinc-400">
                                {run.id} · Started {formatDate(run.created_at)}
                            </p>
                        </div>

                        <div class="flex items-center gap-1.5">
                            {#if run.status === 'failed'}
                                <button
                                    type="button"
                                    disabled={busyRunId === run.id}
                                    onclick={() => retryRun(run.id)}
                                    class="rounded-lg border border-indigo-200 bg-indigo-50 px-2.5 py-1 text-xs font-medium text-indigo-700 hover:bg-indigo-100 disabled:opacity-50 dark:border-indigo-500/30 dark:bg-indigo-500/15 dark:text-indigo-300"
                                >
                                    Retry
                                </button>
                            {/if}
                            {#if run.status === 'pending' || run.status === 'running' || run.status === 'sleeping' || run.status === 'waiting'}
                                <button
                                    type="button"
                                    disabled={busyRunId === run.id}
                                    onclick={() => cancelRun(run.id)}
                                    class="rounded-lg border border-rose-200 bg-rose-50 px-2.5 py-1 text-xs font-medium text-rose-700 hover:bg-rose-100 disabled:opacity-50 dark:border-rose-900/60 dark:bg-rose-950/50 dark:text-rose-300"
                                >
                                    Cancel
                                </button>
                            {/if}
                        </div>
                    </div>
                {/each}
            </div>
        {/if}
    </section>
</AppLayout>
