<script lang="ts">
    import { router, usePage } from '@inertiajs/svelte';
    import AppLayout from '@/layouts/AppLayout.svelte';
    import { getProjectColorStyle } from '@/lib/projectColors';
    import type { ProjectColor, SharedProps, Webhook } from '@/types';

    interface ProjectOption {
        id: number;
        name: string;
        color: ProjectColor;
    }

    interface Props {
        projects: ProjectOption[];
        webhooks: Webhook[];
        available_events: string[];
    }

    let { projects = [], webhooks = [], available_events = [] }: Props = $props();

    const page = usePage<SharedProps>();
    const flashSecret = $derived(
        typeof page.flash?.webhook_secret === 'string' ? page.flash.webhook_secret : null,
    );

    let projectId = $state('');
    let name = $state('');
    let url = $state('');
    let selectedEvents = $state<string[]>(['task.created', 'task.status_changed']);
    let creating = $state(false);
    let formErrors = $state<Record<string, string>>({});
    let copiedSecret = $state(false);
    let busyId = $state<number | null>(null);
    let expandedId = $state<number | null>(null);

    $effect(() => {
        if (!projectId && projects.length > 0) {
            projectId = String(projects[0].id);
        }
    });

    function toggleEvent(ev: string) {
        if (ev === '*') {
            selectedEvents = selectedEvents.includes('*') ? ['task.created'] : ['*'];
            return;
        }
        const withoutStar = selectedEvents.filter((item) => item !== '*');
        if (withoutStar.includes(ev)) {
            if (withoutStar.length === 1) return;
            selectedEvents = withoutStar.filter((item) => item !== ev);
        } else {
            selectedEvents = [...withoutStar, ev];
        }
    }

    function createWebhook(event: SubmitEvent) {
        event.preventDefault();
        if (!projectId) return;
        creating = true;
        formErrors = {};
        router.post(
            `/projects/${projectId}/webhooks`,
            {
                name,
                url,
                events: selectedEvents,
                active: true,
            },
            {
                preserveScroll: true,
                onSuccess: () => {
                    name = '';
                    url = '';
                    selectedEvents = ['task.created', 'task.status_changed'];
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

    function toggleActive(wh: Webhook) {
        busyId = wh.id;
        router.patch(
            `/projects/${wh.project_id}/webhooks/${wh.id}`,
            {
                name: wh.name,
                url: wh.url,
                events: wh.events,
                active: !wh.active,
            },
            {
                preserveScroll: true,
                onFinish: () => {
                    busyId = null;
                },
            },
        );
    }

    function sendPing(wh: Webhook) {
        busyId = wh.id;
        router.post(
            `/projects/${wh.project_id}/webhooks/${wh.id}/test`,
            {},
            {
                preserveScroll: true,
                onFinish: () => {
                    busyId = null;
                    expandedId = wh.id;
                },
            },
        );
    }

    function deleteWebhook(wh: Webhook) {
        if (!window.confirm(`Delete webhook "${wh.name}" and its delivery logs?`)) {
            return;
        }
        busyId = wh.id;
        router.delete(`/projects/${wh.project_id}/webhooks/${wh.id}`, {
            preserveScroll: true,
            onFinish: () => {
                busyId = null;
            },
        });
    }

    async function copySecret(secret: string) {
        if (typeof navigator !== 'undefined' && navigator.clipboard) {
            await navigator.clipboard.writeText(secret);
            copiedSecret = true;
            window.setTimeout(() => {
                copiedSecret = false;
            }, 2200);
        }
    }

    function projectById(id: number): ProjectOption | undefined {
        return projects.find((p) => p.id === id);
    }

    function formatDate(iso: string): string {
        return new Date(iso).toLocaleString('en-US', {
            month: 'short',
            day: 'numeric',
            hour: '2-digit',
            minute: '2-digit',
        });
    }
</script>

<AppLayout
    title="Webhooks"
    description="HMAC-SHA256 signed outgoing webhooks for real-time project integrations"
>
    {#if flashSecret}
        <div class="mb-6 rounded-2xl border border-emerald-200 bg-emerald-50/80 p-5 dark:border-emerald-900/60 dark:bg-emerald-950/35">
            <div class="mb-2 flex flex-wrap items-center justify-between gap-2">
                <p class="text-sm font-semibold text-emerald-900 dark:text-emerald-200">
                    Webhook Signing Secret (shown once)
                </p>
                <button
                    type="button"
                    onclick={() => copySecret(flashSecret)}
                    class="rounded-lg border border-emerald-300 bg-white px-3 py-1 text-xs font-medium text-emerald-800 transition hover:bg-emerald-50 dark:border-emerald-700 dark:bg-zinc-900 dark:text-emerald-300"
                >
                    {copiedSecret ? 'Copied!' : 'Copy secret'}
                </button>
            </div>
            <p class="break-all rounded-lg border border-emerald-200/80 bg-white px-3 py-2 font-mono text-xs text-zinc-900 dark:border-emerald-900/60 dark:bg-zinc-950 dark:text-emerald-200">
                {flashSecret}
            </p>
            <p class="mt-2 text-xs text-emerald-800/80 dark:text-emerald-300/80">
                Verify incoming requests with the <code class="font-mono">X-Largo-Signature-256</code> header (<code class="font-mono">sha256=HMAC_SHA256(secret, body)</code>).
            </p>
        </div>
    {/if}

    <div class="grid gap-6 lg:grid-cols-3">
        <!-- Create Webhook Form -->
        <section class="rounded-2xl border border-zinc-200 bg-white p-6 lg:col-span-1 dark:border-zinc-800 dark:bg-[#141413]">
            <h2 class="text-base font-semibold tracking-tight">Add Webhook Endpoint</h2>
            <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                Only project owners and admins can configure outgoing webhooks.
            </p>

            {#if projects.length === 0}
                <p class="mt-5 rounded-xl border border-dashed border-zinc-200 p-6 text-center text-xs text-zinc-500 dark:border-zinc-800">
                    Create or manage a project first to attach webhook endpoints.
                </p>
            {:else}
                <form onsubmit={createWebhook} class="mt-5 space-y-4">
                    <div>
                        <label
                            for="wh-project"
                            class="mb-1.5 block text-xs font-medium text-zinc-700 dark:text-zinc-300"
                        >
                            Project
                        </label>
                        <select
                            id="wh-project"
                            bind:value={projectId}
                            class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                        >
                            {#each projects as proj (proj.id)}
                                <option value={String(proj.id)}>{proj.name}</option>
                            {/each}
                        </select>
                    </div>

                    <div>
                        <label
                            for="wh-name"
                            class="mb-1.5 block text-xs font-medium text-zinc-700 dark:text-zinc-300"
                        >
                            Endpoint name
                        </label>
                        <input
                            id="wh-name"
                            type="text"
                            required
                            bind:value={name}
                            placeholder="Slack Alerts, CI Trigger..."
                            class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                        />
                        {#if formErrors.name}
                            <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{formErrors.name}</p>
                        {/if}
                    </div>

                    <div>
                        <label
                            for="wh-url"
                            class="mb-1.5 block text-xs font-medium text-zinc-700 dark:text-zinc-300"
                        >
                            Payload URL
                        </label>
                        <input
                            id="wh-url"
                            type="url"
                            required
                            bind:value={url}
                            placeholder="https://example.com/webhooks/largo"
                            class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 font-mono text-xs text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                        />
                        {#if formErrors.url}
                            <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{formErrors.url}</p>
                        {/if}
                    </div>

                    <div>
                        <p class="mb-2 text-xs font-medium text-zinc-700 dark:text-zinc-300">Subscribed events</p>
                        <div class="flex flex-wrap gap-1.5">
                            {#each available_events as ev (ev)}
                                {@const checked = selectedEvents.includes(ev)}
                                <button
                                    type="button"
                                    onclick={() => toggleEvent(ev)}
                                    class={`rounded-lg border px-2 py-1 font-mono text-[11px] font-medium transition ${
                                        checked
                                            ? 'border-indigo-500 bg-indigo-50 text-indigo-700 dark:border-indigo-400 dark:bg-indigo-950/40 dark:text-indigo-200'
                                            : 'border-zinc-200 bg-white text-zinc-600 hover:border-zinc-300 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-400'
                                    }`}
                                >
                                    {ev === '*' ? 'all (*)' : ev}
                                </button>
                            {/each}
                        </div>
                        {#if formErrors.events}
                            <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{formErrors.events}</p>
                        {/if}
                    </div>

                    <button
                        type="submit"
                        disabled={creating}
                        class="w-full rounded-xl bg-indigo-600 px-4 py-2 text-sm font-medium text-white shadow-xs transition hover:bg-indigo-500 disabled:opacity-60"
                    >
                        {creating ? 'Creating webhook...' : 'Create Webhook'}
                    </button>
                </form>
            {/if}
        </section>

        <!-- Configured Webhooks & Logs -->
        <section class="rounded-2xl border border-zinc-200 bg-white p-6 lg:col-span-2 dark:border-zinc-800 dark:bg-[#141413]">
            <div class="mb-4 flex items-center justify-between">
                <div>
                    <h2 class="text-base font-semibold tracking-tight">Configured Endpoints</h2>
                    <p class="text-xs text-zinc-500 dark:text-zinc-400">
                        Delivered asynchronously via queued jobs with 10s timeouts and URL redaction.
                    </p>
                </div>
                <span class="text-xs font-medium text-zinc-500 tabular-nums">{webhooks.length} endpoints</span>
            </div>

            {#if webhooks.length === 0}
                <div class="rounded-xl border border-dashed border-zinc-200 py-12 text-center dark:border-zinc-800">
                    <p class="text-sm font-medium text-zinc-700 dark:text-zinc-300">No webhooks configured yet</p>
                    <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                        Add an HTTPS endpoint to receive real-time signed JSON payloads for project activity.
                    </p>
                </div>
            {:else}
                <div class="space-y-3">
                    {#each webhooks as wh (wh.id)}
                        {@const proj = projectById(wh.project_id)}
                        {@const projStyle = proj ? getProjectColorStyle(proj.color) : null}
                        {@const isExpanded = expandedId === wh.id}
                        <div class="rounded-xl border border-zinc-200/90 p-4 dark:border-zinc-800">
                            <div class="flex flex-wrap items-start justify-between gap-3">
                                <div class="min-w-0 flex-1">
                                    <div class="flex flex-wrap items-center gap-2">
                                        <span class="text-sm font-semibold text-zinc-900 dark:text-zinc-100">
                                            {wh.name}
                                        </span>
                                        <span
                                            class={`rounded-full border px-2 py-0.5 text-[10px] font-medium ${
                                                wh.active
                                                    ? 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-900/60 dark:bg-emerald-950/50 dark:text-emerald-300'
                                                    : 'border-zinc-200 bg-zinc-100 text-zinc-600 dark:border-zinc-700 dark:bg-zinc-800 dark:text-zinc-400'
                                            }`}
                                        >
                                            {wh.active ? 'Active' : 'Paused'}
                                        </span>
                                        {#if proj && projStyle}
                                            <span class={`rounded-full border px-2 py-0.5 text-[10px] font-medium ${projStyle.badge}`}>
                                                {proj.name}
                                            </span>
                                        {/if}
                                    </div>
                                    <p class="mt-1 truncate font-mono text-xs text-zinc-500 dark:text-zinc-400">
                                        {wh.url}
                                    </p>
                                    <div class="mt-2 flex flex-wrap gap-1">
                                        {#each wh.events as ev (ev)}
                                            <span class="rounded bg-zinc-100 px-1.5 py-0.5 font-mono text-[10px] text-zinc-600 dark:bg-zinc-800 dark:text-zinc-300">
                                                {ev}
                                            </span>
                                        {/each}
                                    </div>
                                </div>

                                <div class="flex shrink-0 flex-wrap items-center gap-1.5">
                                    <button
                                        type="button"
                                        disabled={busyId === wh.id}
                                        onclick={() => sendPing(wh)}
                                        class="rounded-lg border border-indigo-200 bg-indigo-50 px-2.5 py-1 text-xs font-medium text-indigo-700 transition hover:bg-indigo-100 disabled:opacity-50 dark:border-indigo-500/30 dark:bg-indigo-500/15 dark:text-indigo-300"
                                    >
                                        Test Ping
                                    </button>
                                    <button
                                        type="button"
                                        disabled={busyId === wh.id}
                                        onclick={() => toggleActive(wh)}
                                        class="rounded-lg border border-zinc-200 bg-white px-2.5 py-1 text-xs font-medium text-zinc-700 transition hover:bg-zinc-50 disabled:opacity-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-300 dark:hover:bg-zinc-800"
                                    >
                                        {wh.active ? 'Pause' : 'Resume'}
                                    </button>
                                    <button
                                        type="button"
                                        onclick={() => (expandedId = isExpanded ? null : wh.id)}
                                        class="rounded-lg border border-zinc-200 bg-white px-2.5 py-1 text-xs font-medium text-zinc-700 transition hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-300 dark:hover:bg-zinc-800"
                                    >
                                        Logs ({wh.deliveries.length})
                                    </button>
                                    <button
                                        type="button"
                                        disabled={busyId === wh.id}
                                        onclick={() => deleteWebhook(wh)}
                                        class="rounded-lg border border-rose-200 bg-rose-50 px-2.5 py-1 text-xs font-medium text-rose-700 transition hover:bg-rose-100 disabled:opacity-50 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300"
                                    >
                                        Delete
                                    </button>
                                </div>
                            </div>

                            {#if isExpanded}
                                <div class="mt-4 border-t border-zinc-100 pt-3 dark:border-zinc-800">
                                    {#if wh.deliveries.length === 0}
                                        <p class="py-3 text-center text-xs text-zinc-500">
                                            No delivery attempts yet. Click "Test Ping" to verify this endpoint.
                                        </p>
                                    {:else}
                                        <div class="space-y-1.5">
                                            {#each wh.deliveries as del (del.id)}
                                                <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-zinc-50 px-3 py-2 text-xs dark:bg-zinc-900/60">
                                                    <div class="flex flex-wrap items-center gap-2">
                                                        <span
                                                            class={`rounded px-1.5 py-0.5 font-mono text-[10px] font-semibold ${
                                                                del.success
                                                                    ? 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-300'
                                                                    : 'bg-rose-100 text-rose-800 dark:bg-rose-950 dark:text-rose-300'
                                                            }`}
                                                        >
                                                            {del.status_code ?? 'ERR'}
                                                        </span>
                                                        <span class="font-mono text-zinc-800 dark:text-zinc-200">
                                                            {del.event}
                                                        </span>
                                                        <span class="text-zinc-400 tabular-nums">{del.duration_ms}ms</span>
                                                        {#if del.error_message}
                                                            <span class="text-rose-600 dark:text-rose-400">
                                                                {del.error_message}
                                                            </span>
                                                        {/if}
                                                    </div>
                                                    <span class="text-[11px] text-zinc-400">
                                                        {formatDate(del.created_at)}
                                                    </span>
                                                </div>
                                            {/each}
                                        </div>
                                    {/if}
                                </div>
                            {/if}
                        </div>
                    {/each}
                </div>
            {/if}
        </section>
    </div>
</AppLayout>
