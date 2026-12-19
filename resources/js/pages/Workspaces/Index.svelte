<script lang="ts">
    import { router, usePage } from '@inertiajs/svelte';
    import AppLayout from '@/layouts/AppLayout.svelte';
    import { getProjectColorStyle } from '@/lib/projectColors';
    import type { ProjectColor, SharedProps, Workspace } from '@/types';

    interface Props {
        items: Workspace[];
        colors: ProjectColor[];
    }

    let { items = [], colors = [] }: Props = $props();

    const page = usePage<SharedProps>();
    const currentUser = $derived(page.props.auth?.user ?? null);
    const activeWorkspaceId = $derived(page.props.current_workspace_id ?? null);

    let name = $state('');
    let color = $state<ProjectColor>('indigo');
    let creating = $state(false);
    let createErrors = $state<Record<string, string>>({});

    let memberEmail = $state<Record<number, string>>({});
    let memberRole = $state<Record<number, 'admin' | 'member'>>({});
    let memberErrors = $state<Record<number, string>>({});
    let busyId = $state<number | null>(null);

    function canManage(ws: Workspace): boolean {
        if (!currentUser) return false;
        if (ws.owner_id === currentUser.id) return true;
        return (ws.members ?? []).some((m) => m.user_id === currentUser.id && m.role === 'admin');
    }

    function createWorkspace(event: SubmitEvent) {
        event.preventDefault();
        creating = true;
        createErrors = {};
        router.post(
            '/workspaces',
            { name, color },
            {
                preserveScroll: true,
                onSuccess: () => {
                    name = '';
                    color = 'indigo';
                },
                onError: (errs) => {
                    createErrors = errs;
                },
                onFinish: () => {
                    creating = false;
                },
            },
        );
    }

    function switchWorkspace(wsId: number | null) {
        router.post(
            '/workspaces/switch',
            { workspace_id: wsId },
            { preserveScroll: true },
        );
    }

    function deleteWorkspace(ws: Workspace) {
        if (!window.confirm(`Delete workspace "${ws.name}"? Projects will be kept as personal/unscoped.`)) {
            return;
        }
        busyId = ws.id;
        router.delete(`/workspaces/${ws.id}`, {
            preserveScroll: true,
            onFinish: () => {
                busyId = null;
            },
        });
    }

    function addMember(event: SubmitEvent, ws: Workspace) {
        event.preventDefault();
        const email = (memberEmail[ws.id] ?? '').trim();
        if (!email) return;
        const role = memberRole[ws.id] ?? 'member';
        busyId = ws.id;
        memberErrors = { ...memberErrors, [ws.id]: '' };
        router.post(
            `/workspaces/${ws.id}/members`,
            { email, role },
            {
                preserveScroll: true,
                onSuccess: () => {
                    memberEmail = { ...memberEmail, [ws.id]: '' };
                },
                onError: (errs) => {
                    memberErrors = { ...memberErrors, [ws.id]: errs.email || 'Could not add member.' };
                },
                onFinish: () => {
                    busyId = null;
                },
            },
        );
    }

    function removeMember(ws: Workspace, memberId: number) {
        router.delete(`/workspaces/${ws.id}/members/${memberId}`, { preserveScroll: true });
    }
</script>

<AppLayout
    title="Workspaces"
    description="Organize teams and projects across isolated workspaces with role-based access"
>
    <div class="grid gap-6 lg:grid-cols-3">
        <!-- Create Workspace -->
        <section class="rounded-2xl border border-zinc-200 bg-white p-6 lg:col-span-1 dark:border-zinc-800 dark:bg-[#141413]">
            <h2 class="text-base font-semibold tracking-tight">Create Workspace</h2>
            <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                Group team projects together and invite collaborators once per workspace.
            </p>

            <form onsubmit={createWorkspace} class="mt-5 space-y-4">
                <div>
                    <label for="ws-name" class="mb-1 block text-xs font-medium text-zinc-700 dark:text-zinc-300">
                        Workspace name
                    </label>
                    <input
                        id="ws-name"
                        type="text"
                        required
                        bind:value={name}
                        placeholder="Engineering, Marketing, Client X..."
                        class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                    />
                    {#if createErrors.name}
                        <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{createErrors.name}</p>
                    {/if}
                </div>

                <div>
                    <label for="ws-color" class="mb-1 block text-xs font-medium text-zinc-700 dark:text-zinc-300">
                        Accent color
                    </label>
                    <select
                        id="ws-color"
                        bind:value={color}
                        class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm capitalize text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                    >
                        {#each colors as c (c)}
                            <option value={c}>{c}</option>
                        {/each}
                    </select>
                </div>

                <button
                    type="submit"
                    disabled={creating}
                    class="w-full rounded-xl bg-indigo-600 px-4 py-2 text-sm font-medium text-white shadow-xs transition hover:bg-indigo-500 disabled:opacity-60"
                >
                    {creating ? 'Creating...' : 'Create Workspace'}
                </button>
            </form>

            <div class="mt-5 border-t border-zinc-100 pt-4 dark:border-zinc-800">
                <button
                    type="button"
                    onclick={() => switchWorkspace(null)}
                    class={`w-full rounded-lg border px-3 py-2 text-xs font-medium transition ${
                        activeWorkspaceId === null
                            ? 'border-indigo-500 bg-indigo-50 text-indigo-700 dark:border-indigo-400 dark:bg-indigo-950/40 dark:text-indigo-200'
                            : 'border-zinc-200 bg-white text-zinc-700 hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-300'
                    }`}
                >
                    {activeWorkspaceId === null ? '✓ Viewing All Workspaces' : 'Switch to All Workspaces'}
                </button>
            </div>
        </section>

        <!-- Workspaces List -->
        <section class="space-y-4 lg:col-span-2">
            {#if items.length === 0}
                <div class="rounded-2xl border border-dashed border-zinc-300 bg-white py-12 text-center dark:border-zinc-800 dark:bg-[#141413]">
                    <p class="text-sm font-medium text-zinc-700 dark:text-zinc-300">No team workspaces yet</p>
                    <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                        Create a workspace to organize projects by team, department, or client.
                    </p>
                </div>
            {:else}
                {#each items as ws (ws.id)}
                    {@const style = getProjectColorStyle(ws.color)}
                    {@const isActive = activeWorkspaceId === ws.id}
                    {@const manageable = canManage(ws)}
                    <div
                        class={`rounded-2xl border bg-white p-5 dark:bg-[#141413] ${
                            isActive
                                ? 'border-indigo-500 ring-2 ring-indigo-500/15'
                                : 'border-zinc-200 dark:border-zinc-800'
                        }`}
                    >
                        <div class="flex flex-wrap items-start justify-between gap-3">
                            <div>
                                <div class="flex flex-wrap items-center gap-2">
                                    <span class={`h-2.5 w-2.5 rounded-full ${style.dot}`}></span>
                                    <h3 class="text-base font-semibold text-zinc-900 dark:text-zinc-100">{ws.name}</h3>
                                    {#if isActive}
                                        <span class="rounded-full bg-indigo-50 px-2 py-0.5 text-[10px] font-semibold text-indigo-700 dark:bg-indigo-500/20 dark:text-indigo-300">
                                            Active
                                        </span>
                                    {/if}
                                </div>
                                <p class="mt-1 font-mono text-[11px] text-zinc-400">
                                    /{ws.slug} · Owner: {ws.owner?.name ?? 'Owner'}
                                </p>
                            </div>

                            <div class="flex flex-wrap items-center gap-2">
                                {#if !isActive}
                                    <button
                                        type="button"
                                        onclick={() => switchWorkspace(ws.id)}
                                        class="rounded-lg bg-zinc-900 px-3 py-1.5 text-xs font-medium text-white hover:bg-zinc-800 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-white"
                                    >
                                        Switch
                                    </button>
                                {/if}
                                {#if currentUser?.id === ws.owner_id}
                                    <button
                                        type="button"
                                        disabled={busyId === ws.id}
                                        onclick={() => deleteWorkspace(ws)}
                                        class="rounded-lg border border-rose-200 bg-rose-50 px-2.5 py-1.5 text-xs font-medium text-rose-700 hover:bg-rose-100 disabled:opacity-50 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300"
                                    >
                                        Delete
                                    </button>
                                {/if}
                            </div>
                        </div>

                        <div class="mt-4 border-t border-zinc-100 pt-4 dark:border-zinc-800">
                            <p class="mb-2 text-xs font-semibold text-zinc-600 dark:text-zinc-300">
                                Members ({(ws.members ?? []).length + 1})
                            </p>
                            <div class="space-y-1.5">
                                <div class="flex items-center justify-between rounded-lg bg-zinc-50 px-3 py-1.5 text-xs dark:bg-zinc-900/60">
                                    <span class="font-medium text-zinc-800 dark:text-zinc-200">
                                        {ws.owner?.name ?? 'Owner'} ({ws.owner?.email ?? ''})
                                    </span>
                                    <span class="rounded bg-indigo-50 px-1.5 py-0.5 text-[10px] font-semibold uppercase text-indigo-700 dark:bg-indigo-500/20 dark:text-indigo-300">
                                        owner
                                    </span>
                                </div>
                                {#each ws.members ?? [] as m (m.id)}
                                    <div class="flex items-center justify-between rounded-lg bg-zinc-50 px-3 py-1.5 text-xs dark:bg-zinc-900/60">
                                        <span class="text-zinc-800 dark:text-zinc-200">
                                            {m.user?.name ?? 'Member'} ({m.user?.email ?? ''})
                                        </span>
                                        <div class="flex items-center gap-2">
                                            <span class="rounded bg-zinc-200 px-1.5 py-0.5 text-[10px] font-semibold uppercase text-zinc-700 dark:bg-zinc-800 dark:text-zinc-300">
                                                {m.role}
                                            </span>
                                            {#if manageable || m.user_id === currentUser?.id}
                                                <button
                                                    type="button"
                                                    onclick={() => removeMember(ws, m.id)}
                                                    class="text-[11px] text-rose-600 hover:underline dark:text-rose-400"
                                                >
                                                    {m.user_id === currentUser?.id ? 'Leave' : 'Remove'}
                                                </button>
                                            {/if}
                                        </div>
                                    </div>
                                {/each}
                            </div>

                            {#if manageable}
                                <form onsubmit={(e) => addMember(e, ws)} class="mt-3 flex flex-wrap items-center gap-2">
                                    <input
                                        type="email"
                                        required
                                        aria-label="Member email"
                                        value={memberEmail[ws.id] ?? ''}
                                        oninput={(e) => {
                                            memberEmail = { ...memberEmail, [ws.id]: e.currentTarget.value };
                                        }}
                                        placeholder="colleague@example.com"
                                        class="min-w-0 flex-1 rounded-lg border border-zinc-300 bg-white px-2.5 py-1.5 text-xs text-zinc-900 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                                    />
                                    <select
                                        aria-label="Member role"
                                        value={memberRole[ws.id] ?? 'member'}
                                        onchange={(e) => {
                                            memberRole = {
                                                ...memberRole,
                                                [ws.id]: e.currentTarget.value as 'admin' | 'member',
                                            };
                                        }}
                                        class="rounded-lg border border-zinc-300 bg-white px-2.5 py-1.5 text-xs text-zinc-900 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                                    >
                                        <option value="member">Member</option>
                                        <option value="admin">Admin</option>
                                    </select>
                                    <button
                                        type="submit"
                                        disabled={busyId === ws.id}
                                        class="rounded-lg border border-indigo-200 bg-indigo-50 px-3 py-1.5 text-xs font-medium text-indigo-700 hover:bg-indigo-100 disabled:opacity-50 dark:border-indigo-500/30 dark:bg-indigo-500/15 dark:text-indigo-300"
                                    >
                                        Add
                                    </button>
                                </form>
                                {#if memberErrors[ws.id]}
                                    <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{memberErrors[ws.id]}</p>
                                {/if}
                            {/if}
                        </div>
                    </div>
                {/each}
            {/if}
        </section>
    </div>
</AppLayout>
