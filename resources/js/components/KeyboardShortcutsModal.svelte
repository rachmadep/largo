<script lang="ts">
    import { closeShortcutsModal, shortcutsModalOpen } from '@/lib/shortcuts';

    let dialogEl = $state<HTMLDialogElement | null>(null);
    let pressedOutside = false;

    const groups = [
        {
            title: 'Navigation',
            items: [
                { keys: ['⌘', 'K'], label: 'Open Command Palette (Search tasks, projects, actions)' },
                { keys: ['G', 'D'], label: 'Go to Dashboard' },
                { keys: ['G', 'P'], label: 'Go to Projects' },
                { keys: ['G', 'O'], label: 'Go to Workspaces & Teams' },
                { keys: ['G', 'I'], label: 'Go to Insights & Analytics' },
                { keys: ['G', 'A'], label: 'Go to Automations & Exports' },
                { keys: ['G', 'T'], label: 'Go to Templates' },
                { keys: ['G', 'W'], label: 'Go to Webhooks' },
                { keys: ['G', 'S'], label: 'Go to Settings' },
            ],
        },
        {
            title: 'Workspace',
            items: [
                { keys: ['N'], label: 'Create a new task' },
                { keys: ['⌘', 'B'], label: 'Collapse or expand desktop sidebar' },
                { keys: ['?'], label: 'Toggle keyboard shortcuts help' },
                { keys: ['Esc'], label: 'Close active dialog, menu, or drawer' },
            ],
        },
    ];

    $effect(() => {
        const el = dialogEl;
        if (!el) return;

        if ($shortcutsModalOpen) {
            if (!el.open) {
                el.showModal();
            }
        } else if (el.open) {
            el.close();
        }
    });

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
    aria-labelledby="shortcuts-modal-title"
    {...({ closedby: 'any' } as Record<string, unknown>)}
    onclose={() => closeShortcutsModal()}
    onpointerdown={handlePointerDown}
    onpointerup={handlePointerUp}
    class="m-auto w-[calc(100%-2rem)] max-w-lg rounded-2xl border border-zinc-200 bg-white p-6 text-zinc-900 shadow-2xl backdrop:bg-zinc-950/55 backdrop:backdrop-blur-xs dark:border-zinc-800 dark:bg-[#141416] dark:text-zinc-100"
>
    <div class="mb-5 flex items-center justify-between gap-4">
        <div>
            <h1 id="shortcuts-modal-title" class="text-lg font-semibold tracking-tight">
                Keyboard Shortcuts
            </h1>
            <p class="mt-0.5 text-xs text-zinc-500 dark:text-zinc-400">
                Navigate Largo faster without leaving your keyboard.
            </p>
        </div>
        <form method="dialog">
            <button
                type="submit"
                aria-label="Close shortcuts dialog"
                class="rounded-lg p-1.5 text-zinc-500 transition hover:bg-zinc-100 dark:text-zinc-400 dark:hover:bg-zinc-800"
            >
                <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                    <path d="M6.28 5.22a.75.75 0 0 0-1.06 1.06L8.94 10l-3.72 3.72a.75.75 0 1 0 1.06 1.06L10 11.06l3.72 3.72a.75.75 0 1 0 1.06-1.06L11.06 10l3.72-3.72a.75.75 0 0 0-1.06-1.06L10 8.94 6.28 5.22Z" />
                </svg>
            </button>
        </form>
    </div>

    <div class="space-y-5">
        {#each groups as group (group.title)}
            <div>
                <h2 class="mb-2 text-[11px] font-semibold tracking-wider text-zinc-400 uppercase dark:text-zinc-500">
                    {group.title}
                </h2>
                <div class="divide-y divide-zinc-100 rounded-xl border border-zinc-200/80 dark:divide-zinc-800 dark:border-zinc-800">
                    {#each group.items as item (item.label)}
                        <div class="flex items-center justify-between gap-4 px-3.5 py-2.5 text-sm">
                            <span class="text-zinc-700 dark:text-zinc-300">{item.label}</span>
                            <div class="flex shrink-0 items-center gap-1">
                                {#each item.keys as key, i (key + i)}
                                    {#if i > 0}
                                        <span class="text-[10px] text-zinc-400">then</span>
                                    {/if}
                                    <kbd class="min-w-6 rounded-md border border-zinc-200 bg-zinc-50 px-1.5 py-0.5 text-center font-mono text-xs font-medium text-zinc-700 shadow-2xs dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200">
                                        {key}
                                    </kbd>
                                {/each}
                            </div>
                        </div>
                    {/each}
                </div>
            </div>
        {/each}
    </div>
</dialog>
