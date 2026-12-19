<script lang="ts">
    import { router, usePage } from '@inertiajs/svelte';
    import type { SharedProps, WorkspaceNotification } from '@/types';

    const page = usePage<SharedProps>();

    let open = $state(false);
    let containerEl = $state<HTMLDivElement | null>(null);
    let checking = $state(false);

    const notifications = $derived(page.props.notifications ?? { unread_count: 0, items: [] });
    const items = $derived(notifications.items ?? []);
    const unreadCount = $derived(notifications.unread_count ?? 0);
    const badgeLabel = $derived(unreadCount > 9 ? '9+' : String(unreadCount));

    $effect(() => {
        if (!open) {
            return;
        }

        const handlePointerDown = (event: PointerEvent) => {
            if (containerEl && event.target instanceof Node && !containerEl.contains(event.target)) {
                open = false;
            }
        };

        const handleKeydown = (event: KeyboardEvent) => {
            if (event.key === 'Escape') {
                open = false;
            }
        };

        document.addEventListener('pointerdown', handlePointerDown);
        document.addEventListener('keydown', handleKeydown);

        return () => {
            document.removeEventListener('pointerdown', handlePointerDown);
            document.removeEventListener('keydown', handleKeydown);
        };
    });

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

    function openNotification(item: WorkspaceNotification) {
        open = false;
        const targetUrl = item.action_url || '/dashboard';

        if (!item.read_at) {
            router.patch(
                `/notifications/${item.id}`,
                {},
                {
                    preserveScroll: true,
                    onSuccess: () => router.visit(targetUrl),
                },
            );
            return;
        }

        router.visit(targetUrl);
    }

    function markAllRead() {
        router.post('/notifications/read-all', {}, { preserveScroll: true });
    }

    function checkRemindersNow() {
        checking = true;
        router.post(
            '/reminders/check',
            {},
            {
                preserveScroll: true,
                onFinish: () => {
                    checking = false;
                },
            },
        );
    }

    function dismissNotification(event: MouseEvent, id: number) {
        event.stopPropagation();
        router.delete(`/notifications/${id}`, { preserveScroll: true });
    }
</script>

<div bind:this={containerEl} class="relative">
    <button
        type="button"
        onclick={() => (open = !open)}
        aria-haspopup="true"
        aria-expanded={open}
        aria-label={unreadCount > 0 ? `Notifications (${unreadCount} unread)` : 'Notifications'}
        title="Notifications"
        class="relative inline-flex items-center justify-center rounded-lg border border-zinc-200 bg-white p-1.5 text-zinc-600 shadow-2xs transition hover:border-zinc-300 hover:bg-zinc-50 hover:text-zinc-900 focus:ring-2 focus:ring-indigo-500/30 focus:outline-none dark:border-zinc-700/80 dark:bg-zinc-900 dark:text-zinc-300 dark:hover:border-zinc-600 dark:hover:bg-zinc-800 dark:hover:text-zinc-100"
    >
        <svg class="h-4 w-4" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
            <path
                fill-rule="evenodd"
                d="M10 2a6 6 0 0 0-6 6c0 1.887-.454 3.665-1.257 5.234a.75.75 0 0 0 .515 1.076 32.91 32.91 0 0 0 3.256.508 3.5 3.5 0 0 0 6.972 0 32.903 32.903 0 0 0 3.256-.508.75.75 0 0 0 .515-1.076A11.448 11.448 0 0 1 16 8a6 6 0 0 0-6-6ZM8.05 14.943a33.54 33.54 0 0 0 3.9 0 2 2 0 0 1-3.9 0Z"
                clip-rule="evenodd"
            />
        </svg>

        {#if unreadCount > 0}
            <span class="absolute -top-1.5 -right-1.5 flex h-4 min-w-4 items-center justify-center rounded-full bg-rose-600 px-1 text-[10px] font-bold text-white ring-2 ring-white dark:ring-[#0E0E10]">
                {badgeLabel}
            </span>
        {/if}
    </button>

    {#if open}
        <div class="absolute right-0 z-50 mt-2 w-80 overflow-hidden rounded-2xl border border-zinc-200 bg-white shadow-xl sm:w-96 dark:border-zinc-800 dark:bg-[#141416]">
            <div class="flex items-center justify-between gap-2 border-b border-zinc-200 px-4 py-3 dark:border-zinc-800">
                <div class="flex items-center gap-2">
                    <h2 class="text-sm font-semibold text-zinc-900 dark:text-zinc-100">Notifications</h2>
                    {#if unreadCount > 0}
                        <span class="rounded-full bg-indigo-50 px-2 py-0.5 text-[11px] font-medium text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-300">
                            {unreadCount} unread
                        </span>
                    {/if}
                </div>

                <div class="flex items-center gap-2">
                    <button
                        type="button"
                        disabled={checking}
                        onclick={checkRemindersNow}
                        class="rounded-md px-2 py-1 text-[11px] font-medium text-indigo-600 transition hover:bg-indigo-50 disabled:opacity-50 dark:text-indigo-400 dark:hover:bg-indigo-950/40"
                    >
                        {checking ? 'Checking...' : 'Check reminders'}
                    </button>
                    {#if unreadCount > 0}
                        <button
                            type="button"
                            onclick={markAllRead}
                            class="rounded-md px-2 py-1 text-[11px] font-medium text-zinc-600 transition hover:bg-zinc-100 dark:text-zinc-400 dark:hover:bg-zinc-800"
                        >
                            Mark all read
                        </button>
                    {/if}
                </div>
            </div>

            <div class="max-h-96 divide-y divide-zinc-100 overflow-y-auto dark:divide-zinc-800/80">
                {#if items.length === 0}
                    <div class="px-4 py-10 text-center">
                        <p class="text-sm font-medium text-zinc-700 dark:text-zinc-300">All caught up</p>
                        <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                            Click &ldquo;Check reminders&rdquo; to scan overdue or due-soon tasks.
                        </p>
                    </div>
                {:else}
                    {#each items as item (item.id)}
                        <div
                            class={`group relative flex items-start gap-3 px-4 py-3 transition hover:bg-zinc-50 dark:hover:bg-zinc-800/50 ${
                                !item.read_at ? 'bg-indigo-50/35 dark:bg-indigo-950/20' : ''
                            }`}
                        >
                            <button
                                type="button"
                                onclick={() => openNotification(item)}
                                class="flex min-w-0 flex-1 items-start gap-3 text-left focus:outline-none"
                            >
                                <span
                                    class={`mt-1.5 h-2 w-2 shrink-0 rounded-full ${
                                        item.read_at
                                            ? 'bg-zinc-300 dark:bg-zinc-700'
                                            : item.kind === 'task_overdue'
                                              ? 'bg-rose-500'
                                              : item.kind === 'project_invited' || item.kind === 'comment_mention'
                                                ? 'bg-indigo-500'
                                                : item.kind === 'task_assigned' || item.kind === 'sprint_rollover'
                                                  ? 'bg-sky-500'
                                                  : item.kind === 'export_ready'
                                                    ? 'bg-emerald-500'
                                                    : 'bg-amber-500'
                                    }`}
                                ></span>

                                <div class="min-w-0 flex-1">
                                    <div class="flex flex-wrap items-center gap-1.5">
                                        <span
                                            class={`rounded-full px-1.5 py-0.5 text-[10px] font-semibold uppercase ${
                                                item.kind === 'task_overdue'
                                                    ? 'bg-rose-100 text-rose-700 dark:bg-rose-950/60 dark:text-rose-300'
                                                    : item.kind === 'project_invited' || item.kind === 'comment_mention'
                                                      ? 'bg-indigo-100 text-indigo-700 dark:bg-indigo-950/60 dark:text-indigo-300'
                                                      : item.kind === 'task_assigned' || item.kind === 'sprint_rollover'
                                                        ? 'bg-sky-100 text-sky-700 dark:bg-sky-950/60 dark:text-sky-300'
                                                        : item.kind === 'export_ready'
                                                          ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300'
                                                          : 'bg-amber-100 text-amber-700 dark:bg-amber-950/60 dark:text-amber-300'
                                            }`}
                                        >
                                            {item.kind === 'task_overdue'
                                                ? 'Overdue'
                                                : item.kind === 'project_invited'
                                                  ? 'Invite'
                                                  : item.kind === 'comment_mention'
                                                    ? 'Mention'
                                                    : item.kind === 'task_assigned'
                                                      ? 'Assigned'
                                                      : item.kind === 'export_ready'
                                                        ? 'Export'
                                                        : item.kind === 'sprint_rollover'
                                                          ? 'Rollover'
                                                          : 'Due Soon'}
                                        </span>
                                        <span class="text-[11px] text-zinc-400 dark:text-zinc-500">
                                            {formatRelativeTime(item.created_at)}
                                        </span>
                                    </div>
                                    <p class="mt-1 truncate text-xs font-medium text-zinc-900 dark:text-zinc-100">
                                        {item.title}
                                    </p>
                                    <p class="mt-0.5 line-clamp-2 text-xs text-zinc-500 dark:text-zinc-400">
                                        {item.body}
                                    </p>
                                </div>
                            </button>

                            <button
                                type="button"
                                onclick={(event) => dismissNotification(event, item.id)}
                                title="Dismiss notification"
                                aria-label="Dismiss notification"
                                class="shrink-0 rounded-md p-1 text-zinc-400 opacity-70 transition hover:bg-zinc-200/70 hover:text-zinc-700 group-hover:opacity-100 dark:hover:bg-zinc-700 dark:hover:text-zinc-200"
                            >
                                <svg class="h-3.5 w-3.5" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                                    <path d="M6.28 5.22a.75.75 0 0 0-1.06 1.06L8.94 10l-3.72 3.72a.75.75 0 1 0 1.06 1.06L10 11.06l3.72 3.72a.75.75 0 1 0 1.06-1.06L11.06 10l3.72-3.72a.75.75 0 0 0-1.06-1.06L10 8.94 6.28 5.22Z" />
                                </svg>
                            </button>
                        </div>
                    {/each}
                {/if}
            </div>
        </div>
    {/if}
</div>
