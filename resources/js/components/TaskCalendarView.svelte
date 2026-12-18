<script lang="ts">
    import { getProjectColorStyle } from '@/lib/projectColors';
    import type { Task } from '@/types';

    interface Props {
        tasks: Task[];
        onSelectTask: (taskId: number) => void;
        onCreateForDate: (isoDate: string) => void;
    }

    let { tasks, onSelectTask, onCreateForDate }: Props = $props();

    const now = new Date();
    let currentYear = $state(now.getFullYear());
    let currentMonth = $state(now.getMonth()); // 0-indexed

    const todayISO = $derived.by(() => {
        const y = now.getFullYear();
        const m = String(now.getMonth() + 1).padStart(2, '0');
        const d = String(now.getDate()).padStart(2, '0');
        return `${y}-${m}-${d}`;
    });

    const monthLabel = $derived(
        new Date(currentYear, currentMonth, 1).toLocaleDateString('en-US', {
            month: 'long',
            year: 'numeric',
        }),
    );

    const tasksByDate = $derived.by(() => {
        const map = new Map<string, Task[]>();
        for (const task of tasks) {
            if (!task.due_date) continue;
            const list = map.get(task.due_date) ?? [];
            list.push(task);
            map.set(task.due_date, list);
        }
        return map;
    });

    const unscheduledTasks = $derived(tasks.filter((t) => !t.due_date));

    interface CalendarCell {
        iso: string;
        day: number;
        inMonth: boolean;
    }

    const calendarCells = $derived.by<CalendarCell[]>(() => {
        const firstDay = new Date(currentYear, currentMonth, 1);
        const startWeekday = firstDay.getDay(); // 0 = Sun
        const daysInMonth = new Date(currentYear, currentMonth + 1, 0).getDate();
        const daysInPrevMonth = new Date(currentYear, currentMonth, 0).getDate();

        const cells: CalendarCell[] = [];
        for (let i = startWeekday - 1; i >= 0; i--) {
            const d = daysInPrevMonth - i;
            const dt = new Date(currentYear, currentMonth - 1, d);
            cells.push({
                iso: toISO(dt),
                day: d,
                inMonth: false,
            });
        }
        for (let d = 1; d <= daysInMonth; d++) {
            const dt = new Date(currentYear, currentMonth, d);
            cells.push({
                iso: toISO(dt),
                day: d,
                inMonth: true,
            });
        }
        const remainder = (7 - (cells.length % 7)) % 7;
        for (let d = 1; d <= remainder; d++) {
            const dt = new Date(currentYear, currentMonth + 1, d);
            cells.push({
                iso: toISO(dt),
                day: d,
                inMonth: false,
            });
        }
        return cells;
    });

    function toISO(dt: Date): string {
        const y = dt.getFullYear();
        const m = String(dt.getMonth() + 1).padStart(2, '0');
        const d = String(dt.getDate()).padStart(2, '0');
        return `${y}-${m}-${d}`;
    }

    function prevMonth() {
        if (currentMonth === 0) {
            currentMonth = 11;
            currentYear -= 1;
        } else {
            currentMonth -= 1;
        }
    }

    function nextMonth() {
        if (currentMonth === 11) {
            currentMonth = 0;
            currentYear += 1;
        } else {
            currentMonth += 1;
        }
    }

    function goToday() {
        const today = new Date();
        currentYear = today.getFullYear();
        currentMonth = today.getMonth();
    }

    const WEEKDAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
</script>

<section class="mt-5 space-y-4">
    <div class="overflow-hidden rounded-2xl border border-zinc-200 bg-white dark:border-zinc-800 dark:bg-[#141413]">
        <div class="flex flex-wrap items-center justify-between gap-3 border-b border-zinc-200 px-5 py-3.5 dark:border-zinc-800">
            <h2 class="text-base font-semibold tracking-tight text-zinc-900 dark:text-zinc-100">{monthLabel}</h2>
            <div class="flex items-center gap-1.5">
                <button
                    type="button"
                    onclick={prevMonth}
                    aria-label="Previous month"
                    class="rounded-lg border border-zinc-200 bg-white px-2.5 py-1.5 text-xs font-medium text-zinc-700 transition hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800"
                >
                    ← Prev
                </button>
                <button
                    type="button"
                    onclick={goToday}
                    class="rounded-lg border border-zinc-200 bg-zinc-50 px-3 py-1.5 text-xs font-medium text-zinc-800 transition hover:bg-zinc-100 dark:border-zinc-700 dark:bg-zinc-800 dark:text-zinc-100 dark:hover:bg-zinc-700"
                >
                    Today
                </button>
                <button
                    type="button"
                    onclick={nextMonth}
                    aria-label="Next month"
                    class="rounded-lg border border-zinc-200 bg-white px-2.5 py-1.5 text-xs font-medium text-zinc-700 transition hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800"
                >
                    Next →
                </button>
            </div>
        </div>

        <div class="grid grid-cols-7 border-b border-zinc-200 bg-zinc-50/80 text-center text-[11px] font-semibold tracking-wider text-zinc-500 uppercase dark:border-zinc-800 dark:bg-zinc-900/60 dark:text-zinc-400">
            {#each WEEKDAYS as dayName (dayName)}
                <div class="py-2">{dayName}</div>
            {/each}
        </div>

        <div class="grid grid-cols-7 divide-x divide-y divide-zinc-200/80 dark:divide-zinc-800/80">
            {#each calendarCells as cell (cell.iso)}
                {@const dayTasks = tasksByDate.get(cell.iso) ?? []}
                {@const isToday = cell.iso === todayISO}
                <div
                    class={`group relative flex min-h-[124px] flex-col p-2 transition ${
                        cell.inMonth
                            ? 'bg-white dark:bg-[#141413]'
                            : 'bg-zinc-50/60 text-zinc-400 dark:bg-zinc-950/40 dark:text-zinc-600'
                    }`}
                >
                    <div class="mb-1.5 flex items-center justify-between">
                        <span
                            class={`inline-flex h-6 w-6 items-center justify-center rounded-full text-xs font-semibold tabular-nums ${
                                isToday
                                    ? 'bg-indigo-600 text-white'
                                    : cell.inMonth
                                      ? 'text-zinc-700 dark:text-zinc-200'
                                      : 'text-zinc-400 dark:text-zinc-600'
                            }`}
                        >
                            {cell.day}
                        </span>
                        <button
                            type="button"
                            onclick={() => onCreateForDate(cell.iso)}
                            title={`Add task due ${cell.iso}`}
                            aria-label={`Add task due ${cell.iso}`}
                            class="rounded-md p-1 text-zinc-400 opacity-0 transition group-hover:opacity-100 hover:bg-zinc-100 hover:text-zinc-800 focus:opacity-100 dark:hover:bg-zinc-800 dark:hover:text-zinc-200"
                        >
                            <svg class="h-3.5 w-3.5" viewBox="0 0 20 20" fill="currentColor">
                                <path d="M10.75 4.75a.75.75 0 0 0-1.5 0v4.5h-4.5a.75.75 0 0 0 0 1.5h4.5v4.5a.75.75 0 0 0 1.5 0v-4.5h4.5a.75.75 0 0 0 0-1.5h-4.5v-4.5Z" />
                            </svg>
                        </button>
                    </div>

                    <div class="flex flex-1 flex-col gap-1 overflow-y-auto">
                        {#each dayTasks as task (task.id)}
                            {@const style = task.project ? getProjectColorStyle(task.project.color) : getProjectColorStyle('zinc')}
                            <button
                                type="button"
                                onclick={() => onSelectTask(task.id)}
                                class={`flex w-full items-center gap-1.5 truncate rounded-md border px-1.5 py-1 text-left text-[11px] font-medium transition hover:brightness-95 ${style.badge} ${
                                    task.status === 'done' ? 'line-through opacity-60' : ''
                                }`}
                            >
                                <span class={`h-1.5 w-1.5 shrink-0 rounded-full ${style.dot}`}></span>
                                <span class="truncate">{task.title}</span>
                            </button>
                        {/each}
                    </div>
                </div>
            {/each}
        </div>
    </div>

    {#if unscheduledTasks.length > 0}
        <div class="rounded-2xl border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#141413]">
            <div class="mb-2.5 flex items-center justify-between">
                <p class="text-xs font-semibold tracking-wider text-zinc-500 uppercase dark:text-zinc-400">
                    Unscheduled Tasks ({unscheduledTasks.length})
                </p>
                <span class="text-[11px] text-zinc-400">Click to open and assign a due date</span>
            </div>
            <div class="flex flex-wrap gap-2">
                {#each unscheduledTasks as task (task.id)}
                    <button
                        type="button"
                        onclick={() => onSelectTask(task.id)}
                        class="inline-flex items-center gap-1.5 rounded-full border border-zinc-200 bg-zinc-50 px-3 py-1 text-xs font-medium text-zinc-700 transition hover:bg-zinc-100 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800"
                    >
                        <span>{task.title}</span>
                    </button>
                {/each}
            </div>
        </div>
    {/if}
</section>
