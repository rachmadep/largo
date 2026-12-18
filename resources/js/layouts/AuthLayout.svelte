<script lang="ts">
    import { Link, usePage } from '@inertiajs/svelte';
    import type { Snippet } from 'svelte';
    import LargoLogo from '@/components/LargoLogo.svelte';
    import ThemeToggle from '@/components/ThemeToggle.svelte';
    import type { SharedProps } from '@/types';

    interface Props {
        title: string;
        subtitle: string;
        badge?: string;
        headline?: string;
        children: Snippet;
    }

    let {
        title,
        subtitle,
        badge = 'Largo Workspace · Real-Time Sync',
        headline = 'Calm momentum for real-time work.',
        children,
    }: Props = $props();

    const page = usePage<SharedProps>();
    const brandName = $derived(page.props.name || 'Largo');
</script>

<svelte:head>
    <title>{title} — {brandName}</title>
</svelte:head>

<div class="grid min-h-screen bg-white text-zinc-900 lg:grid-cols-12 dark:bg-[#09090B] dark:text-[#EDEDEC]">
    <!-- Left Brand Showcase Panel -->
    <aside class="relative hidden overflow-hidden bg-gradient-to-br from-[#0B1024] via-[#1E1B4B] to-[#0F172A] p-10 text-white lg:col-span-6 lg:flex lg:flex-col lg:justify-between xl:col-span-7 xl:p-14">
        <div
            aria-hidden="true"
            class="pointer-events-none absolute inset-0 opacity-25 [background-image:linear-gradient(to_right,rgba(255,255,255,0.06)_1px,transparent_1px),linear-gradient(to_bottom,rgba(255,255,255,0.06)_1px,transparent_1px)] [background-size:48px_48px]"
        ></div>
        <div aria-hidden="true" class="pointer-events-none absolute -top-28 -left-20 h-80 w-80 rounded-full bg-indigo-500/25 blur-3xl"></div>
        <div aria-hidden="true" class="pointer-events-none absolute -right-24 -bottom-24 h-80 w-80 rounded-full bg-sky-400/20 blur-3xl"></div>

        <div class="relative z-10 flex items-center justify-between">
            <Link href="/" class="inline-flex rounded-lg focus:ring-2 focus:ring-sky-400/60 focus:outline-none">
                <LargoLogo size="md" name={brandName} inverted={true} />
            </Link>
            <span class="inline-flex items-center gap-1.5 rounded-full border border-white/15 bg-white/10 px-3 py-1 text-xs font-medium text-indigo-100 backdrop-blur-xs">
                <span class="h-1.5 w-1.5 animate-pulse rounded-full bg-sky-400"></span>
                {badge}
            </span>
        </div>

        <div class="relative z-10 my-auto py-8">
            <h2 class="max-w-xl font-serif text-4xl leading-[1.1] tracking-tight text-white xl:text-5xl">
                {headline}
            </h2>
            <p class="mt-4 max-w-lg text-sm leading-relaxed text-indigo-100/75 xl:text-base">
                Organize projects, glide tasks across live Kanban columns, track subtasks, and keep attachments synced in real time across every tab.
            </p>

            <!-- Stylized Mini Kanban Preview Card -->
            <div class="mt-8 max-w-xl rounded-2xl border border-white/12 bg-slate-950/50 p-5 shadow-2xl backdrop-blur-md">
                <div class="mb-4 flex items-center justify-between">
                    <div class="flex items-center gap-2">
                        <span class="h-2.5 w-2.5 rounded-full bg-white/25"></span>
                        <span class="h-2.5 w-2.5 rounded-full bg-white/15"></span>
                        <span class="h-2.5 w-2.5 rounded-full bg-white/10"></span>
                        <span class="ml-2 text-xs font-medium text-indigo-200/80">Product Launch Board</span>
                    </div>
                    <span class="inline-flex items-center gap-1.5 rounded-full border border-sky-400/30 bg-sky-400/15 px-2.5 py-0.5 text-[11px] font-medium text-sky-200">
                        <span class="h-1.5 w-1.5 rounded-full bg-sky-400"></span>
                        Live Sync
                    </span>
                </div>

                <div class="grid grid-cols-3 gap-3 text-xs">
                    <div class="space-y-2 rounded-xl border border-white/8 bg-white/5 p-3">
                        <div class="flex items-center justify-between text-[11px] font-semibold text-indigo-200/75">
                            <span>To Do</span>
                            <span>2</span>
                        </div>
                        <div class="rounded-lg border border-white/10 bg-white/5 p-2.5">
                            <div class="mb-1.5 flex items-center gap-1.5">
                                <span class="h-1.5 w-1.5 rounded-full bg-amber-400"></span>
                                <span class="text-[10px] text-amber-200/90">Backend Core</span>
                            </div>
                            <p class="font-medium text-white/90">Policy audit &amp; rate limits</p>
                        </div>
                    </div>

                    <div class="space-y-2 rounded-xl border border-indigo-400/40 bg-indigo-500/15 p-3">
                        <div class="flex items-center justify-between text-[11px] font-semibold text-sky-300">
                            <span>In Progress</span>
                            <span>1</span>
                        </div>
                        <div class="rounded-lg border border-sky-400/40 bg-indigo-600/30 p-2.5 shadow-sm">
                            <div class="mb-1.5 flex items-center gap-1.5">
                                <span class="h-1.5 w-1.5 rounded-full bg-sky-400"></span>
                                <span class="text-[10px] text-sky-200">Svelte UI</span>
                            </div>
                            <p class="font-medium text-white">Kanban real-time sync</p>
                            <div class="mt-2 flex items-center gap-2">
                                <div class="h-1.5 flex-1 overflow-hidden rounded-full bg-white/15">
                                    <div class="h-full w-3/4 rounded-full bg-sky-400"></div>
                                </div>
                                <span class="text-[10px] font-medium text-sky-200">3/4</span>
                            </div>
                        </div>
                    </div>

                    <div class="space-y-2 rounded-xl border border-white/8 bg-white/5 p-3">
                        <div class="flex items-center justify-between text-[11px] font-semibold text-emerald-300/85">
                            <span>Done</span>
                            <span>4</span>
                        </div>
                        <div class="rounded-lg border border-emerald-400/25 bg-emerald-500/10 p-2.5">
                            <div class="mb-1.5 flex items-center gap-1.5">
                                <span class="h-1.5 w-1.5 rounded-full bg-emerald-400"></span>
                                <span class="text-[10px] text-emerald-200">DevOps</span>
                            </div>
                            <p class="font-medium text-white/90">PostgreSQL 16 setup</p>
                        </div>
                    </div>
                </div>
            </div>
        </div>

        <div class="relative z-10 grid grid-cols-3 gap-4 border-t border-white/10 pt-6 text-xs">
            <div>
                <p class="font-semibold text-white">Instant Reverb Sync</p>
                <p class="mt-0.5 text-indigo-200/70">Multi-tab WebSocket updates</p>
            </div>
            <div>
                <p class="font-semibold text-white">Private Attachments</p>
                <p class="mt-0.5 text-indigo-200/70">Scoped disk downloads</p>
            </div>
            <div>
                <p class="font-semibold text-white">Policy-Protected</p>
                <p class="mt-0.5 text-indigo-200/70">Session auth &amp; Go speed</p>
            </div>
        </div>
    </aside>

    <!-- Right Form Panel -->
    <main class="flex min-h-screen flex-col justify-between px-6 py-6 sm:px-10 lg:col-span-6 xl:col-span-5">
        <div class="flex items-center justify-between gap-4">
            <div class="lg:hidden">
                <Link href="/" class="inline-flex items-center">
                    <LargoLogo size="sm" name={brandName} />
                </Link>
            </div>
            <div class="hidden lg:block">
                <Link
                    href="/"
                    class="inline-flex items-center gap-1.5 text-xs font-medium text-zinc-500 transition hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-zinc-100"
                >
                    <svg class="h-3.5 w-3.5" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                        <path
                            fill-rule="evenodd"
                            d="M17 10a.75.75 0 0 1-.75.75H5.612l4.158 3.96a.75.75 0 1 1-1.04 1.08l-5.5-5.25a.75.75 0 0 1 0-1.08l5.5-5.25a.75.75 0 1 1 1.04 1.08L5.612 9.25H16.25A.75.75 0 0 1 17 10Z"
                            clip-rule="evenodd"
                        />
                    </svg>
                    <span>Back to home</span>
                </Link>
            </div>
            <ThemeToggle showLabel={true} />
        </div>

        <div class="mx-auto flex w-full max-w-[400px] flex-1 flex-col justify-center py-8">
            <div class="mb-7">
                <h1 class="text-2xl font-semibold tracking-tight text-zinc-950 dark:text-white">{title}</h1>
                <p class="mt-1.5 text-sm text-zinc-600 dark:text-zinc-400">{subtitle}</p>
            </div>

            {@render children()}
        </div>

        <p class="text-center text-xs text-zinc-400 dark:text-zinc-500">
            {brandName} · Calm momentum for real-time work.
        </p>
    </main>
</div>
