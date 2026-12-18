<script lang="ts">
    import { Link, usePage } from '@inertiajs/svelte';
    import LargoLogo from '@/components/LargoLogo.svelte';
    import ThemeToggle from '@/components/ThemeToggle.svelte';
    import type { SharedProps } from '@/types';

    interface Props {
        laravelVersion: string;
    }

    let { laravelVersion }: Props = $props();
    const page = usePage<SharedProps>();
    const isAuthenticated = $derived(Boolean(page.props.auth?.user));
    const brandName = $derived(page.props.name || 'Largo');
</script>

<svelte:head>
    <title>{brandName} — Calm momentum for real-time work.</title>
</svelte:head>

<div class="flex min-h-screen flex-col items-center bg-slate-50 p-6 text-[#1b1b18] lg:justify-center lg:p-8 dark:bg-[#09090B]">
    <div class="mb-4 flex w-full max-w-[335px] items-center justify-end lg:max-w-4xl">
        <ThemeToggle showLabel={true} />
    </div>
    <div class="flex w-full items-center justify-center opacity-100 transition-opacity duration-750 lg:grow">
        <main class="flex w-full max-w-[335px] flex-col-reverse overflow-hidden rounded-2xl shadow-[0px_1px_2px_rgba(0,0,0,0.04),0px_16px_40px_-14px_rgba(30,27,75,0.16)] lg:max-w-4xl lg:flex-row dark:shadow-none">
            <div class="relative z-10 flex-1 rounded-br-2xl rounded-bl-2xl bg-white p-6 pb-6 text-[13px] leading-[20px] shadow-[inset_0px_0px_0px_1px_rgba(26,26,0,0.12)] lg:rounded-tl-2xl lg:rounded-br-none lg:px-14 lg:pt-12 lg:pb-10 dark:bg-[#161615] dark:text-[#EDEDEC] dark:shadow-[inset_0px_0px_0px_1px_#fffaed22]">
                <div class="mb-6">
                    <LargoLogo size="md" name={brandName} />
                </div>

                <h1 class="mb-2 text-xl font-semibold tracking-tight text-zinc-900 dark:text-zinc-100">
                    Calm momentum for real-time work.
                </h1>
                <p class="mb-5 text-[#706f6c] dark:text-[#A1A09A]">
                    Largo brings your projects, live Kanban boards, subtasks, comments, and private attachments into one fast, focused workspace.
                </p>

                <ul class="mb-6 flex flex-col">
                    <li class="relative flex items-start gap-3.5 py-2 before:absolute before:top-5 before:bottom-0 before:left-[0.4rem] before:border-l before:border-indigo-200 dark:before:border-indigo-900/60">
                        <span class="relative mt-1 bg-white py-0.5 dark:bg-[#161615]">
                            <span class="flex h-3.5 w-3.5 items-center justify-center rounded-full border border-indigo-300 bg-indigo-50 dark:border-indigo-700 dark:bg-indigo-950">
                                <span class="h-1.5 w-1.5 rounded-full bg-indigo-600 dark:bg-sky-400"></span>
                            </span>
                        </span>
                        <span>
                            <strong class="font-medium text-zinc-900 dark:text-zinc-100">Live Kanban &amp; List views</strong>
                            — drag-and-drop task flow synced instantly across tabs via Reverb WebSockets.
                        </span>
                    </li>
                    <li class="relative flex items-start gap-3.5 py-2 before:absolute before:top-0 before:bottom-0 before:left-[0.4rem] before:border-l before:border-indigo-200 dark:before:border-indigo-900/60">
                        <span class="relative mt-1 bg-white py-0.5 dark:bg-[#161615]">
                            <span class="flex h-3.5 w-3.5 items-center justify-center rounded-full border border-indigo-300 bg-indigo-50 dark:border-indigo-700 dark:bg-indigo-950">
                                <span class="h-1.5 w-1.5 rounded-full bg-indigo-600 dark:bg-sky-400"></span>
                            </span>
                        </span>
                        <span>
                            <strong class="font-medium text-zinc-900 dark:text-zinc-100">Focused task drawer</strong>
                            — checklist subtasks, comments, and private file attachments in one slide-over.
                        </span>
                    </li>
                    <li class="relative flex items-start gap-3.5 py-2 before:absolute before:top-0 before:bottom-4 before:left-[0.4rem] before:border-l before:border-indigo-200 dark:before:border-indigo-900/60">
                        <span class="relative mt-1 bg-white py-0.5 dark:bg-[#161615]">
                            <span class="flex h-3.5 w-3.5 items-center justify-center rounded-full border border-indigo-300 bg-indigo-50 dark:border-indigo-700 dark:bg-indigo-950">
                                <span class="h-1.5 w-1.5 rounded-full bg-indigo-600 dark:bg-sky-400"></span>
                            </span>
                        </span>
                        <span>
                            <strong class="font-medium text-zinc-900 dark:text-zinc-100">Structured project spaces</strong>
                            — color-coded categories, quick filters, and per-user ownership policies.
                        </span>
                    </li>
                </ul>

                <ul class="flex flex-wrap gap-3 text-sm leading-normal">
                    {#if isAuthenticated}
                        <li>
                            <Link
                                href="/dashboard"
                                class="inline-block rounded-lg bg-indigo-600 px-5 py-2 text-sm font-medium text-white shadow-xs transition hover:bg-indigo-500 dark:bg-indigo-500 dark:hover:bg-indigo-400"
                            >
                                Open Workspace
                            </Link>
                        </li>
                    {:else}
                        <li>
                            <Link
                                href="/login"
                                class="inline-block rounded-lg bg-indigo-600 px-5 py-2 text-sm font-medium text-white shadow-xs transition hover:bg-indigo-500 dark:bg-indigo-500 dark:hover:bg-indigo-400"
                            >
                                Sign in
                            </Link>
                        </li>
                        <li>
                            <Link
                                href="/register"
                                class="inline-block rounded-lg border border-zinc-300 px-5 py-2 text-sm font-medium text-zinc-900 transition hover:border-zinc-400 hover:bg-zinc-50 dark:border-zinc-700 dark:text-zinc-100 dark:hover:border-zinc-600 dark:hover:bg-zinc-800"
                            >
                                Get started
                            </Link>
                        </li>
                    {/if}
                </ul>

                <p class="mt-6 text-xs text-[#706f6c] lg:mt-8 dark:text-[#A1A09A]">
                    Powered by Laravel for Go v{laravelVersion} · Svelte 5 · Inertia v3
                </p>
            </div>

            <div class="relative -mb-px flex w-full shrink-0 flex-col justify-between overflow-hidden rounded-t-2xl bg-gradient-to-br from-[#1E1B4B] via-[#3730A3] to-[#0F172A] p-8 text-white lg:mb-0 lg:-ml-px lg:w-[400px] lg:rounded-t-none lg:rounded-r-2xl">
                <div class="pointer-events-none absolute -top-20 -right-16 h-56 w-56 rounded-full bg-sky-400/20 blur-3xl"></div>
                <div class="pointer-events-none absolute -bottom-24 -left-12 h-56 w-56 rounded-full bg-indigo-400/20 blur-3xl"></div>

                <div class="relative space-y-3">
                    <span class="inline-flex items-center gap-2 rounded-full border border-sky-300/30 bg-white/10 px-3 py-1 text-xs font-medium text-sky-100 backdrop-blur-xs">
                        <span class="h-1.5 w-1.5 rounded-full bg-sky-400"></span>
                        Largo Workspace · Real-Time Sync
                    </span>
                    <h2 class="font-serif text-3xl leading-tight">
                        Focused work<br />moves in rhythm.
                    </h2>
                </div>

                <div class="relative mt-8 grid grid-cols-2 gap-2.5 text-xs">
                    <div class="rounded-xl border border-white/15 bg-slate-950/35 p-3 backdrop-blur-xs">
                        <p class="text-indigo-200/75">Live Sync</p>
                        <p class="mt-0.5 font-semibold text-white">Reverb WebSockets</p>
                    </div>
                    <div class="rounded-xl border border-white/15 bg-slate-950/35 p-3 backdrop-blur-xs">
                        <p class="text-indigo-200/75">Kanban &amp; List</p>
                        <p class="mt-0.5 font-semibold text-white">Drag &amp; Drop Flow</p>
                    </div>
                    <div class="rounded-xl border border-white/15 bg-slate-950/35 p-3 backdrop-blur-xs">
                        <p class="text-indigo-200/75">Task Context</p>
                        <p class="mt-0.5 font-semibold text-white">Subtasks &amp; Files</p>
                    </div>
                    <div class="rounded-xl border border-white/15 bg-slate-950/35 p-3 backdrop-blur-xs">
                        <p class="text-indigo-200/75">Fast Runtime</p>
                        <p class="mt-0.5 font-semibold text-white">Go + PostgreSQL</p>
                    </div>
                </div>
            </div>
        </main>
    </div>
</div>
