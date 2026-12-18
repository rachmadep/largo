<script lang="ts">
    import { Form, router, usePage } from '@inertiajs/svelte';
    import { getProjectColorStyle } from '@/lib/projectColors';
    import type { Project, ProjectInvitation, ProjectMember, ProjectRole, SharedProps } from '@/types';

    interface Props {
        project: Project | null;
        currentUserId: number | null;
        onClose: () => void;
    }

    let { project, currentUserId, onClose }: Props = $props();
    const page = usePage<SharedProps>();

    let dialogEl = $state<HTMLDialogElement | null>(null);
    let email = $state('');
    let role = $state<ProjectRole>('member');
    let busyMemberId = $state<number | null>(null);
    let busyInviteId = $state<number | null>(null);
    let copiedInvite = $state(false);
    let pressedOutside = false;

    const projectStyle = $derived(project ? getProjectColorStyle(project.color) : null);
    const members = $derived(project?.members ?? []);
    const invitations = $derived(project?.invitations ?? []);
    const inviteUrl = $derived(typeof page.flash?.invite_url === 'string' ? page.flash.invite_url : null);
    const isOwner = $derived(Boolean(project && currentUserId && project.user_id === currentUserId));
    const currentMembership = $derived(
        members.find((m) => m.user_id === currentUserId) ?? null,
    );
    const canManage = $derived(isOwner || currentMembership?.role === 'admin');

    $effect(() => {
        const el = dialogEl;
        if (!el) return;

        if (project) {
            if (!el.open) {
                email = '';
                role = 'member';
                el.showModal();
            }
        } else if (el.open) {
            el.close();
        }
    });

    function initialsFor(name?: string | null): string {
        return (name ?? 'U')
            .split(' ')
            .filter(Boolean)
            .slice(0, 2)
            .map((part) => part[0]?.toUpperCase() ?? '')
            .join('');
    }

    function updateRole(member: ProjectMember, nextRole: ProjectRole) {
        if (!project || member.role === nextRole) return;
        busyMemberId = member.id;
        router.patch(
            `/projects/${project.id}/members/${member.id}`,
            { role: nextRole },
            {
                preserveScroll: true,
                onFinish: () => {
                    busyMemberId = null;
                },
            },
        );
    }

    function removeMember(member: ProjectMember) {
        if (!project) return;
        const isSelf = member.user_id === currentUserId;
        const promptText = isSelf
            ? `Leave shared project "${project.name}"?`
            : `Remove ${member.user?.name ?? 'this member'} from "${project.name}"?`;
        if (!window.confirm(promptText)) {
            return;
        }
        busyMemberId = member.id;
        router.delete(`/projects/${project.id}/members/${member.id}`, {
            preserveScroll: true,
            onFinish: () => {
                busyMemberId = null;
                if (isSelf) {
                    onClose();
                }
            },
        });
    }

    function revokeInvitation(inv: ProjectInvitation) {
        if (!project) return;
        busyInviteId = inv.id;
        router.delete(`/projects/${project.id}/invitations/${inv.id}`, {
            preserveScroll: true,
            onFinish: () => {
                busyInviteId = null;
            },
        });
    }

    async function copyInviteUrl(urlText: string) {
        if (typeof navigator !== 'undefined' && navigator.clipboard) {
            await navigator.clipboard.writeText(urlText);
            copiedInvite = true;
            window.setTimeout(() => {
                copiedInvite = false;
            }, 2000);
        }
    }

    function isOutsideDialog(event: PointerEvent, el: HTMLDialogElement): boolean {
        const rect = el.getBoundingClientRect();
        return (
            event.clientX < rect.left ||
            event.clientX > rect.right ||
            event.clientY < rect.top ||
            event.clientY > rect.bottom
        );
    }

    function handlePointerDown(event: PointerEvent) {
        if (!dialogEl || 'closedBy' in HTMLDialogElement.prototype) return;
        pressedOutside = isOutsideDialog(event, dialogEl);
    }

    function handlePointerUp(event: PointerEvent) {
        if (!dialogEl || 'closedBy' in HTMLDialogElement.prototype) return;
        if (pressedOutside && isOutsideDialog(event, dialogEl)) {
            dialogEl.close();
        }
        pressedOutside = false;
    }
</script>

<dialog
    bind:this={dialogEl}
    aria-labelledby="project-members-title"
    {...({ closedby: 'any' } as Record<string, unknown>)}
    onclose={() => onClose()}
    onpointerdown={handlePointerDown}
    onpointerup={handlePointerUp}
    class="m-auto w-[calc(100%-2rem)] max-w-lg rounded-2xl border border-zinc-200 bg-white p-6 text-zinc-900 shadow-2xl backdrop:bg-zinc-950/55 backdrop:backdrop-blur-xs dark:border-zinc-800 dark:bg-[#141416] dark:text-zinc-100"
>
    {#if project}
        <div class="mb-5 flex items-start justify-between gap-4">
            <div class="min-w-0">
                <div class="flex items-center gap-2">
                    {#if projectStyle}
                        <span class={`h-2.5 w-2.5 shrink-0 rounded-full ${projectStyle.dot}`}></span>
                    {/if}
                    <h1 id="project-members-title" class="truncate text-lg font-semibold tracking-tight">
                        {project.name} Members
                    </h1>
                </div>
                <p class="mt-0.5 text-xs text-zinc-500 dark:text-zinc-400">
                    {canManage
                        ? 'Invite registered Largo users to collaborate in real time and assign tasks.'
                        : 'Collaborators with access to this shared project board.'}
                </p>
            </div>
            <form method="dialog">
                <button
                    type="submit"
                    aria-label="Close members dialog"
                    class="rounded-lg p-1.5 text-zinc-500 transition hover:bg-zinc-100 dark:text-zinc-400 dark:hover:bg-zinc-800"
                >
                    <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                        <path d="M6.28 5.22a.75.75 0 0 0-1.06 1.06L8.94 10l-3.72 3.72a.75.75 0 1 0 1.06 1.06L10 11.06l3.72 3.72a.75.75 0 1 0 1.06-1.06L11.06 10l3.72-3.72a.75.75 0 0 0-1.06-1.06L10 8.94 6.28 5.22Z" />
                    </svg>
                </button>
            </form>
        </div>

        {#if canManage}
            {#key `invite-${project.id}`}
                <Form
                    action={`/projects/${project.id}/members`}
                    method="post"
                    resetOnSuccess
                    onSuccess={() => {
                        email = '';
                        role = 'member';
                    }}
                    options={{ preserveScroll: true }}
                    class="mb-5 rounded-xl border border-zinc-200 bg-zinc-50/70 p-3.5 dark:border-zinc-800 dark:bg-zinc-900/50"
                >
                    {#snippet children({ errors, processing })}
                        <p class="mb-2.5 text-xs font-semibold text-zinc-700 dark:text-zinc-300">
                            Invite collaborator
                        </p>
                        <div class="flex flex-col gap-2 sm:flex-row">
                            <input
                                type="email"
                                name="email"
                                required
                                bind:value={email}
                                placeholder="colleague@example.com (e.g. nadia@example.com)"
                                class="flex-1 rounded-lg border border-zinc-300 bg-white px-3 py-1.5 text-sm text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                            />
                            <select
                                name="role"
                                bind:value={role}
                                aria-label="Member role"
                                class="rounded-lg border border-zinc-300 bg-white px-2.5 py-1.5 text-sm text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                            >
                                <option value="member">Member</option>
                                <option value="admin">Admin</option>
                            </select>
                            <button
                                type="submit"
                                disabled={processing}
                                class="rounded-lg bg-indigo-600 px-3.5 py-1.5 text-sm font-medium text-white shadow-2xs transition hover:bg-indigo-500 disabled:opacity-50"
                            >
                                {processing ? 'Adding...' : 'Invite'}
                            </button>
                        </div>
                        {#if errors.email}
                            <p class="mt-1.5 text-xs text-rose-600 dark:text-rose-400">{errors.email}</p>
                        {/if}
                    {/snippet}
                </Form>
            {/key}

            {#if inviteUrl}
                <div class="mb-4 rounded-xl border border-indigo-200 bg-indigo-50/70 p-3 text-xs dark:border-indigo-500/30 dark:bg-indigo-950/35">
                    <div class="mb-1.5 flex items-center justify-between gap-2">
                        <span class="font-semibold text-indigo-800 dark:text-indigo-200">Shareable Invite Link</span>
                        <button
                            type="button"
                            onclick={() => copyInviteUrl(inviteUrl)}
                            class="rounded-md border border-indigo-200 bg-white px-2 py-0.5 text-[11px] font-medium text-indigo-700 hover:bg-indigo-50 dark:border-indigo-500/40 dark:bg-zinc-900 dark:text-indigo-300"
                        >
                            {copiedInvite ? 'Copied!' : 'Copy link'}
                        </button>
                    </div>
                    <p class="truncate font-mono text-[11px] text-indigo-700/90 dark:text-indigo-300/90">{inviteUrl}</p>
                </div>
            {/if}
        {/if}

        <div class="max-h-72 space-y-2 overflow-y-auto">
            <!-- Owner row -->
            <div class="flex items-center justify-between gap-3 rounded-xl border border-zinc-200/80 px-3.5 py-2.5 dark:border-zinc-800">
                <div class="flex min-w-0 items-center gap-2.5">
                    <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-indigo-600 to-violet-600 text-xs font-semibold text-white">
                        {initialsFor(project.user?.name ?? 'Owner')}
                    </span>
                    <div class="min-w-0">
                        <p class="truncate text-sm font-medium text-zinc-900 dark:text-zinc-100">
                            {project.user?.name ?? 'Project Owner'}
                            {#if isOwner}
                                <span class="ml-1 text-xs text-zinc-400">(you)</span>
                            {/if}
                        </p>
                        {#if project.user?.email}
                            <p class="truncate text-xs text-zinc-500 dark:text-zinc-400">{project.user.email}</p>
                        {/if}
                    </div>
                </div>
                <span class="shrink-0 rounded-full border border-indigo-200 bg-indigo-50 px-2.5 py-0.5 text-[11px] font-semibold text-indigo-700 dark:border-indigo-500/30 dark:bg-indigo-500/15 dark:text-indigo-300">
                    Owner
                </span>
            </div>

            <!-- Member rows -->
            {#if members.length === 0}
                <p class="py-4 text-center text-xs text-zinc-500 dark:text-zinc-400">
                    No collaborators yet. Invite a teammate above to share this project board.
                </p>
            {:else}
                {#each members as member (member.id)}
                    {@const isSelf = member.user_id === currentUserId}
                    <div class="flex items-center justify-between gap-3 rounded-xl border border-zinc-200/80 px-3.5 py-2.5 dark:border-zinc-800">
                        <div class="flex min-w-0 items-center gap-2.5">
                            <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-zinc-200 text-xs font-semibold text-zinc-700 dark:bg-zinc-800 dark:text-zinc-200">
                                {initialsFor(member.user?.name)}
                            </span>
                            <div class="min-w-0">
                                <p class="truncate text-sm font-medium text-zinc-900 dark:text-zinc-100">
                                    {member.user?.name ?? `User #${member.user_id}`}
                                    {#if isSelf}
                                        <span class="ml-1 text-xs text-zinc-400">(you)</span>
                                    {/if}
                                </p>
                                {#if member.user?.email}
                                    <p class="truncate text-xs text-zinc-500 dark:text-zinc-400">{member.user.email}</p>
                                {/if}
                            </div>
                        </div>

                        <div class="flex shrink-0 items-center gap-2">
                            {#if canManage}
                                <select
                                    aria-label={`Role for ${member.user?.name ?? 'member'}`}
                                    disabled={busyMemberId === member.id}
                                    value={member.role}
                                    onchange={(e) => updateRole(member, e.currentTarget.value as ProjectRole)}
                                    class="rounded-lg border border-zinc-200 bg-zinc-50 px-2 py-1 text-xs font-medium text-zinc-700 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200"
                                >
                                    <option value="member">Member</option>
                                    <option value="admin">Admin</option>
                                </select>
                            {:else}
                                <span class="rounded-full border border-zinc-200 bg-zinc-100 px-2.5 py-0.5 text-[11px] font-medium capitalize text-zinc-700 dark:border-zinc-700 dark:bg-zinc-800 dark:text-zinc-300">
                                    {member.role}
                                </span>
                            {/if}

                            {#if canManage || isSelf}
                                <button
                                    type="button"
                                    disabled={busyMemberId === member.id}
                                    onclick={() => removeMember(member)}
                                    class="rounded-lg border border-rose-200 bg-rose-50 px-2 py-1 text-xs font-medium text-rose-700 transition hover:bg-rose-100 disabled:opacity-50 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300 dark:hover:bg-rose-950/80"
                                >
                                    {isSelf ? 'Leave' : 'Remove'}
                                </button>
                            {/if}
                        </div>
                    </div>
                {/each}
            {/if}

            {#if invitations.length > 0}
                <div class="pt-3">
                    <p class="mb-2 text-[11px] font-semibold tracking-wider text-zinc-400 uppercase dark:text-zinc-500">
                        Pending Invitations ({invitations.length})
                    </p>
                    <div class="space-y-1.5">
                        {#each invitations as inv (inv.id)}
                            <div class="flex items-center justify-between gap-3 rounded-xl border border-dashed border-zinc-200 px-3.5 py-2 dark:border-zinc-800">
                                <div class="min-w-0">
                                    <p class="truncate text-xs font-medium text-zinc-800 dark:text-zinc-200">{inv.email}</p>
                                    <p class="text-[11px] capitalize text-zinc-500 dark:text-zinc-400">
                                        {inv.role} · Pending acceptance
                                    </p>
                                </div>
                                {#if canManage}
                                    <button
                                        type="button"
                                        disabled={busyInviteId === inv.id}
                                        onclick={() => revokeInvitation(inv)}
                                        class="rounded-lg border border-zinc-200 bg-white px-2 py-1 text-xs font-medium text-zinc-600 transition hover:border-rose-200 hover:bg-rose-50 hover:text-rose-700 disabled:opacity-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-300"
                                    >
                                        Revoke
                                    </button>
                                {/if}
                            </div>
                        {/each}
                    </div>
                </div>
            {/if}
        </div>
    {/if}
</dialog>
