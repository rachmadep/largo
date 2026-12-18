import type { ProjectColor } from '@/types';

export const PROJECT_COLOR_STYLES: Record<
    ProjectColor,
    { label: string; dot: string; bar: string; badge: string; ring: string }
> = {
    indigo: {
        label: 'Indigo',
        dot: 'bg-indigo-500',
        bar: 'bg-indigo-500',
        badge: 'border-indigo-200 bg-indigo-50 text-indigo-700 dark:border-indigo-900/60 dark:bg-indigo-950/50 dark:text-indigo-300',
        ring: 'ring-indigo-500',
    },
    emerald: {
        label: 'Emerald',
        dot: 'bg-emerald-500',
        bar: 'bg-emerald-500',
        badge: 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-900/60 dark:bg-emerald-950/50 dark:text-emerald-300',
        ring: 'ring-emerald-500',
    },
    amber: {
        label: 'Amber',
        dot: 'bg-amber-500',
        bar: 'bg-amber-500',
        badge: 'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-900/60 dark:bg-amber-950/50 dark:text-amber-300',
        ring: 'ring-amber-500',
    },
    rose: {
        label: 'Rose',
        dot: 'bg-rose-500',
        bar: 'bg-rose-500',
        badge: 'border-rose-200 bg-rose-50 text-rose-700 dark:border-rose-900/60 dark:bg-rose-950/50 dark:text-rose-300',
        ring: 'ring-rose-500',
    },
    sky: {
        label: 'Sky',
        dot: 'bg-sky-500',
        bar: 'bg-sky-500',
        badge: 'border-sky-200 bg-sky-50 text-sky-700 dark:border-sky-900/60 dark:bg-sky-950/50 dark:text-sky-300',
        ring: 'ring-sky-500',
    },
    violet: {
        label: 'Violet',
        dot: 'bg-violet-500',
        bar: 'bg-violet-500',
        badge: 'border-violet-200 bg-violet-50 text-violet-700 dark:border-violet-900/60 dark:bg-violet-950/50 dark:text-violet-300',
        ring: 'ring-violet-500',
    },
    zinc: {
        label: 'Zinc',
        dot: 'bg-zinc-500',
        bar: 'bg-zinc-500',
        badge: 'border-zinc-200 bg-zinc-100 text-zinc-700 dark:border-zinc-700 dark:bg-zinc-800 dark:text-zinc-300',
        ring: 'ring-zinc-500',
    },
};

export function getProjectColorStyle(color?: string) {
    if (color && color in PROJECT_COLOR_STYLES) {
        return PROJECT_COLOR_STYLES[color as ProjectColor];
    }
    return PROJECT_COLOR_STYLES.indigo;
}
