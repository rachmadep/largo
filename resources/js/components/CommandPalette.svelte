<script lang="ts">
    import { router, usePage } from '@inertiajs/svelte';
    import { getProjectColorStyle } from '@/lib/projectColors';
    import { toggleSidebar } from '@/lib/sidebar';
    import {
        closeCommandPalette,
        commandPaletteOpen,
        openShortcutsModal,
        triggerNewTask,
    } from '@/lib/shortcuts';
    import { resolvedTheme, toggleTheme } from '@/lib/theme';
    import type { Project, SharedProps, Task } from '@/types';

    interface PaletteItem {
        id: string;
        group: 'Actions' | 'Projects' | 'Tasks';
        label: string;
        subtitle?: string;
        shortcut?: string;
        dotClass?: string;
        badge?: string;
        run: () => void;
    }

    const page = usePage<SharedProps>();
    const features = $derived(page.props.features ?? {});

    let dialogEl = $state<HTMLDialogElement | null>(null);
    let inputEl = $state<HTMLInputElement | null>(null);
    let query = $state('');
    let activeIndex = $state(0);
    let loading = $state(false);
    let projects = $state<Project[]>([]);
    let tasks = $state<Task[]>([]);
    let pressedOutside = false;

    const quickActions = $derived<PaletteItem[]>([
        {
            id: 'action-new-task',
            group: 'Actions',
            label: 'Create new task',
            subtitle: 'Add a task to your workspace',
            shortcut: 'N',
            run: () => triggerNewTask(page.url, (url) => router.visit(url)),
        },
        {
            id: 'action-board',
            group: 'Actions',
            label: 'Open Kanban board',
            subtitle: 'Go to your main board view',
            shortcut: 'G D',
            run: () => router.visit('/dashboard?view=board'),
        },
        {
            id: 'action-list',
            group: 'Actions',
            label: 'Open List view',
            subtitle: 'Inspect all tasks in table layout',
            run: () => router.visit('/dashboard?view=list'),
        },
        ...(features.calendar_view !== false
            ? [
                  {
                      id: 'action-calendar',
                      group: 'Actions' as const,
                      label: 'Open Calendar view',
                      subtitle: 'Browse scheduled tasks by due date',
                      run: () => router.visit('/dashboard?view=calendar'),
                  },
              ]
            : []),
        {
            id: 'action-projects',
            group: 'Actions',
            label: 'Manage projects',
            subtitle: 'Create or organize color-coded spaces',
            shortcut: 'G P',
            run: () => router.visit('/projects'),
        },
        {
            id: 'action-workspaces',
            group: 'Actions',
            label: 'Manage Workspaces & Teams',
            subtitle: 'Switch teams and manage workspace members',
            shortcut: 'G O',
            run: () => router.visit('/workspaces'),
        },
        {
            id: 'action-insights',
            group: 'Actions',
            label: 'Open Insights & Analytics',
            subtitle: 'Completion trends, team workload, and activity log',
            shortcut: 'G I',
            run: () => router.visit('/insights'),
        },
        {
            id: 'action-automations',
            group: 'Actions',
            label: 'Automations & Exports',
            subtitle: 'CSV/JSON exports and sprint rollover workflows',
            shortcut: 'G A',
            run: () => router.visit('/automations'),
        },
        {
            id: 'action-templates',
            group: 'Actions',
            label: 'Manage Templates',
            subtitle: 'Reusable task checklists and project blueprints',
            shortcut: 'G T',
            run: () => router.visit('/templates'),
        },
        ...(features.project_webhooks !== false
            ? [
                  {
                      id: 'action-webhooks',
                      group: 'Actions' as const,
                      label: 'Manage Webhooks',
                      subtitle: 'Outgoing HMAC-signed project webhooks & delivery logs',
                      shortcut: 'G W',
                      run: () => router.visit('/webhooks'),
                  },
              ]
            : []),
        {
            id: 'action-settings',
            group: 'Actions',
            label: 'Account settings',
            subtitle: 'Appearance, profile, and password',
            shortcut: 'G S',
            run: () => router.visit('/settings'),
        },
        {
            id: 'action-sidebar',
            group: 'Actions',
            label: 'Toggle sidebar',
            subtitle: 'Collapse or expand desktop navigation',
            shortcut: '⌘B',
            run: () => toggleSidebar(),
        },
        {
            id: 'action-theme',
            group: 'Actions',
            label: $resolvedTheme === 'dark' ? 'Switch to Light mode' : 'Switch to Dark mode',
            subtitle: 'Override or restore workspace color theme',
            run: () => toggleTheme(),
        },
        {
            id: 'action-shortcuts',
            group: 'Actions',
            label: 'Keyboard shortcuts',
            subtitle: 'View available navigation hotkeys',
            shortcut: '?',
            run: () => openShortcutsModal(),
        },
    ]);

    const filteredActions = $derived.by(() => {
        const needle = query.trim().toLowerCase();
        if (!needle) {
            return quickActions;
        }
        return quickActions.filter(
            (item) =>
                item.label.toLowerCase().includes(needle) ||
                (item.subtitle?.toLowerCase().includes(needle) ?? false),
        );
    });

    const projectItems = $derived<PaletteItem[]>(
        projects.map((project) => {
            const style = getProjectColorStyle(project.color);
            const count = project.tasks_count ?? 0;
            return {
                id: `project-${project.id}`,
                group: 'Projects',
                label: project.name,
                subtitle: project.description ?? 'Open filtered project board',
                dotClass: style.dot,
                badge: `${count} ${count === 1 ? 'task' : 'tasks'}`,
                run: () => router.visit(`/dashboard?project_id=${project.id}`),
            };
        }),
    );

    const taskItems = $derived<PaletteItem[]>(
        tasks.map((task) => {
            const dotClass =
                task.status === 'done'
                    ? 'bg-emerald-500'
                    : task.status === 'in_progress'
                      ? 'bg-blue-500'
                      : 'bg-zinc-400';
            const statusText =
                task.status === 'done'
                    ? 'Done'
                    : task.status === 'in_progress'
                      ? 'In Progress'
                      : 'To Do';
            return {
                id: `task-${task.id}`,
                group: 'Tasks',
                label: task.title,
                subtitle: task.project ? `${task.project.name} · ${statusText}` : `Uncategorized · ${statusText}`,
                dotClass,
                badge: task.priority,
                run: () => router.visit(`/dashboard?task=${task.id}`),
            };
        }),
    );

    const flatItems = $derived<PaletteItem[]>([
        ...filteredActions,
        ...projectItems,
        ...taskItems,
    ]);

    const groupedSections = $derived.by(() => {
        const sections: { title: PaletteItem['group']; items: { item: PaletteItem; index: number }[] }[] = [];
        let cursor = 0;

        for (const [title, list] of [
            ['Actions', filteredActions],
            ['Projects', projectItems],
            ['Tasks', taskItems],
        ] as const) {
            if (list.length === 0) continue;
            sections.push({
                title,
                items: list.map((item) => ({ item, index: cursor++ })),
            });
        }
        return sections;
    });

    $effect(() => {
        const el = dialogEl;
        if (!el) return;

        if ($commandPaletteOpen) {
            if (!el.open) {
                query = '';
                activeIndex = 0;
                el.showModal();
                window.requestAnimationFrame(() => inputEl?.focus());
            }
        } else if (el.open) {
            el.close();
        }
    });

    $effect(() => {
        if (!$commandPaletteOpen) {
            return;
        }

        const currentQuery = query.trim();
        const controller = new AbortController();
        loading = true;

        const timer = window.setTimeout(
            async () => {
                try {
                    const url = `/search?q=${encodeURIComponent(currentQuery)}`;
                    const response = await fetch(url, {
                        headers: { Accept: 'application/json' },
                        signal: controller.signal,
                    });
                    if (!response.ok) {
                        return;
                    }
                    const payload = (await response.json()) as {
                        projects?: Project[];
                        tasks?: Task[];
                    };
                    projects = payload.projects ?? [];
                    tasks = payload.tasks ?? [];
                    activeIndex = 0;
                } catch (err) {
                    if (err instanceof DOMException && err.name === 'AbortError') {
                        return;
                    }
                } finally {
                    loading = false;
                }
            },
            currentQuery === '' ? 0 : 150,
        );

        return () => {
            window.clearTimeout(timer);
            controller.abort();
        };
    });

    function runItem(item: PaletteItem) {
        closeCommandPalette();
        item.run();
    }

    function handleInputKeydown(event: KeyboardEvent) {
        const count = flatItems.length;
        if (count === 0) {
            return;
        }

        if (event.key === 'ArrowDown') {
            event.preventDefault();
            activeIndex = (activeIndex + 1) % count;
            return;
        }

        if (event.key === 'ArrowUp') {
            event.preventDefault();
            activeIndex = (activeIndex - 1 + count) % count;
            return;
        }

        if (event.key === 'Enter') {
            event.preventDefault();
            const chosen = flatItems[activeIndex];
            if (chosen) {
                runItem(chosen);
            }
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
    aria-label="Command palette"
    {...({ closedby: 'any' } as Record<string, unknown>)}
    onclose={() => closeCommandPalette()}
    onpointerdown={handlePointerDown}
    onpointerup={handlePointerUp}
    class="m-auto mt-[12vh] w-[calc(100%-2rem)] max-w-xl overflow-hidden rounded-2xl border border-zinc-200 bg-white p-0 text-zinc-900 shadow-2xl backdrop:bg-zinc-950/55 backdrop:backdrop-blur-xs dark:border-zinc-800 dark:bg-[#121215] dark:text-zinc-100"
>
    <div class="flex items-center gap-3 border-b border-zinc-200 px-4 py-3 dark:border-zinc-800">
        <svg class="h-4.5 w-4.5 shrink-0 text-zinc-400" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
            <path
                fill-rule="evenodd"
                d="M9 3.5a5.5 5.5 0 1 0 0 11 5.5 5.5 0 0 0 0-11ZM2 9a7 7 0 1 1 12.452 4.391l3.328 3.329a.75.75 0 1 1-1.06 1.06l-3.329-3.328A7 7 0 0 1 2 9Z"
                clip-rule="evenodd"
            />
        </svg>
        <input
            bind:this={inputEl}
            bind:value={query}
            onkeydown={handleInputKeydown}
            type="search"
            aria-label="Search tasks, projects, or actions"
            placeholder="Search tasks, projects, or type a command..."
            class="w-full bg-transparent text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none dark:text-zinc-100 dark:placeholder:text-zinc-500"
        />
        {#if loading}
            <span class="shrink-0 text-[11px] font-medium text-indigo-500">Searching...</span>
        {/if}
        <button
            type="button"
            onclick={() => closeCommandPalette()}
            class="shrink-0 rounded-md border border-zinc-200 px-1.5 py-0.5 text-[11px] font-medium text-zinc-500 hover:bg-zinc-100 dark:border-zinc-700 dark:text-zinc-400 dark:hover:bg-zinc-800"
        >
            Esc
        </button>
    </div>

    <div class="max-h-[56vh] overflow-y-auto p-2">
        {#if groupedSections.length === 0}
            <div class="px-4 py-10 text-center text-sm text-zinc-500 dark:text-zinc-400">
                No matching tasks, projects, or commands for &ldquo;{query}&rdquo;.
            </div>
        {:else}
            {#each groupedSections as section (section.title)}
                <div class="mb-2 last:mb-0">
                    <p class="px-3 py-1.5 text-[11px] font-semibold tracking-wider text-zinc-400 uppercase dark:text-zinc-500">
                        {section.title}
                    </p>
                    <div class="space-y-0.5">
                        {#each section.items as entry (entry.item.id)}
                            {@const isSelected = activeIndex === entry.index}
                            <button
                                type="button"
                                onmouseenter={() => (activeIndex = entry.index)}
                                onclick={() => runItem(entry.item)}
                                class={`flex w-full items-center justify-between gap-3 rounded-xl px-3 py-2 text-left transition ${
                                    isSelected
                                        ? 'bg-indigo-50 text-indigo-950 dark:bg-indigo-500/15 dark:text-white'
                                        : 'text-zinc-700 hover:bg-zinc-100/80 dark:text-zinc-300 dark:hover:bg-zinc-800/60'
                                }`}
                            >
                                <div class="flex min-w-0 items-center gap-2.5">
                                    {#if entry.item.dotClass}
                                        <span class={`h-2.5 w-2.5 shrink-0 rounded-full ${entry.item.dotClass}`}></span>
                                    {:else}
                                        <span class="flex h-5 w-5 shrink-0 items-center justify-center rounded-md bg-zinc-100 text-[11px] font-semibold text-zinc-600 dark:bg-zinc-800 dark:text-zinc-300">
                                            ⌘
                                        </span>
                                    {/if}
                                    <div class="min-w-0">
                                        <p class="truncate text-sm font-medium">{entry.item.label}</p>
                                        {#if entry.item.subtitle}
                                            <p class="truncate text-xs text-zinc-500 dark:text-zinc-400">
                                                {entry.item.subtitle}
                                            </p>
                                        {/if}
                                    </div>
                                </div>

                                <div class="flex shrink-0 items-center gap-2">
                                    {#if entry.item.badge}
                                        <span class="rounded-full border border-zinc-200 bg-white px-2 py-0.5 text-[11px] font-medium capitalize text-zinc-600 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-300">
                                            {entry.item.badge}
                                        </span>
                                    {/if}
                                    {#if entry.item.shortcut}
                                        <kbd class="rounded-md border border-zinc-200 bg-zinc-50 px-1.5 py-0.5 font-mono text-[11px] text-zinc-500 dark:border-zinc-700 dark:bg-zinc-800 dark:text-zinc-300">
                                            {entry.item.shortcut}
                                        </kbd>
                                    {/if}
                                </div>
                            </button>
                        {/each}
                    </div>
                </div>
            {/each}
        {/if}
    </div>

    <div class="flex items-center justify-between border-t border-zinc-200 bg-zinc-50/80 px-4 py-2 text-[11px] text-zinc-500 dark:border-zinc-800 dark:bg-zinc-900/60 dark:text-zinc-400">
        <div class="flex items-center gap-3">
            <span><kbd class="font-mono">↑↓</kbd> Navigate</span>
            <span><kbd class="font-mono">↵</kbd> Open</span>
            <span><kbd class="font-mono">Esc</kbd> Close</span>
        </div>
        <span>Largo Quick Search</span>
    </div>
</dialog>
