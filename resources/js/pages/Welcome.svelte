<script lang="ts">
    import { Link, usePage } from '@inertiajs/svelte';
    import type { SharedProps } from '@/types';

    interface Props {
        laravelVersion: string;
    }

    let { laravelVersion }: Props = $props();
    const page = usePage<SharedProps>();
    const isAuthenticated = $derived(Boolean(page.props.auth?.user));
</script>

<svelte:head>
    <title>Laravel Go + Svelte</title>
</svelte:head>

<div class="flex min-h-screen flex-col items-center bg-[#FDFDFC] p-6 text-[#1b1b18] lg:justify-center lg:p-8 dark:bg-[#0a0a0a]">
    <div class="flex w-full items-center justify-center opacity-100 transition-opacity duration-750 lg:grow">
        <main class="flex w-full max-w-[335px] flex-col-reverse rounded-lg shadow-[0px_1px_2px_rgba(0,0,0,0.04),0px_12px_32px_-12px_rgba(0,0,0,0.1)] lg:max-w-4xl lg:flex-row dark:shadow-none">
            <div class="relative z-10 flex-1 rounded-br-lg rounded-bl-lg bg-white p-6 pb-6 text-[13px] leading-[20px] shadow-[inset_0px_0px_0px_1px_rgba(26,26,0,0.16)] lg:rounded-tl-lg lg:rounded-br-none lg:px-16 lg:pt-14 lg:pb-10 dark:bg-[#161615] dark:text-[#EDEDEC] dark:shadow-[inset_0px_0px_0px_1px_#fffaed2d]">
                <div class="mb-6 flex items-center gap-2.5">
                    <span class="flex h-7 w-7 items-center justify-center rounded-lg bg-[#F53003] text-xs font-bold text-white">
                        L
                    </span>
                    <span class="text-base font-semibold tracking-tight">Laravel Go + Svelte</span>
                </div>

                <h1 class="mb-1 text-base font-medium">Let&apos;s get started</h1>
                <p class="mb-3 text-[#706f6c] dark:text-[#A1A09A]">
                    Full-stack Go backend powered by Inertia v3, Svelte 5, Tailwind CSS v4, and PostgreSQL.
                </p>

                <ul class="mb-5 flex flex-col lg:mb-6">
                    <li class="relative flex items-center gap-4 py-2 before:absolute before:top-1/2 before:bottom-0 before:left-[0.4rem] before:border-l before:border-[#e3e3e0] dark:before:border-[#3E3E3A]">
                        <span class="relative bg-white py-1 dark:bg-[#161615]">
                            <span class="flex h-3.5 w-3.5 items-center justify-center rounded-full border border-[#e3e3e0] bg-[#FDFDFC] dark:border-[#3E3E3A] dark:bg-[#161615]">
                                <span class="h-1.5 w-1.5 rounded-full bg-[#dbdbd7] dark:bg-[#3E3E3A]"></span>
                            </span>
                        </span>
                        <span>
                            Read the
                            <a
                                href="https://laravel.com/go/docs"
                                target="_blank"
                                rel="noreferrer"
                                class="ml-1 inline-flex items-center space-x-1 font-medium text-zinc-900 underline underline-offset-4 hover:text-black dark:text-[#EDEDEC] dark:hover:text-white"
                            >
                                <span>Laravel Go Docs</span>
                            </a>
                        </span>
                    </li>
                    <li class="relative flex items-center gap-4 py-2 before:absolute before:top-0 before:bottom-1/2 before:left-[0.4rem] before:border-l before:border-[#e3e3e0] dark:before:border-[#3E3E3A]">
                        <span class="relative bg-white py-1 dark:bg-[#161615]">
                            <span class="flex h-3.5 w-3.5 items-center justify-center rounded-full border border-[#e3e3e0] bg-[#FDFDFC] dark:border-[#3E3E3A] dark:bg-[#161615]">
                                <span class="h-1.5 w-1.5 rounded-full bg-[#dbdbd7] dark:bg-[#3E3E3A]"></span>
                            </span>
                        </span>
                        <span>
                            Built with
                            <a
                                href="https://svelte.dev/docs"
                                target="_blank"
                                rel="noreferrer"
                                class="ml-1 inline-flex items-center space-x-1 font-medium text-zinc-900 underline underline-offset-4 hover:text-black dark:text-[#EDEDEC] dark:hover:text-white"
                            >
                                <span>Svelte 5 &amp; Inertia</span>
                            </a>
                        </span>
                    </li>
                </ul>

                <ul class="flex flex-wrap gap-3 text-sm leading-normal">
                    {#if isAuthenticated}
                        <li>
                            <Link
                                href="/dashboard"
                                class="inline-block rounded-sm border border-black bg-[#1b1b18] px-5 py-1.5 text-sm leading-normal text-white hover:border-black hover:bg-black dark:border-[#eeeeec] dark:bg-[#eeeeec] dark:text-[#1C1C1A] dark:hover:border-white dark:hover:bg-white"
                            >
                                Open Dashboard
                            </Link>
                        </li>
                    {:else}
                        <li>
                            <Link
                                href="/login"
                                class="inline-block rounded-sm border border-black bg-[#1b1b18] px-5 py-1.5 text-sm leading-normal text-white hover:border-black hover:bg-black dark:border-[#eeeeec] dark:bg-[#eeeeec] dark:text-[#1C1C1A] dark:hover:border-white dark:hover:bg-white"
                            >
                                Sign in
                            </Link>
                        </li>
                        <li>
                            <Link
                                href="/register"
                                class="inline-block rounded-sm border border-[#19140035] px-5 py-1.5 text-sm leading-normal text-[#1b1b18] hover:border-[#1915014a] dark:border-[#3E3E3A] dark:text-[#EDEDEC] dark:hover:border-[#62605b]"
                            >
                                Register
                            </Link>
                        </li>
                    {/if}
                </ul>

                <p class="mt-6 text-[#706f6c] lg:mt-8 dark:text-[#A1A09A]">
                    Laravel Go v{laravelVersion}
                </p>
            </div>

            <div class="relative -mb-px flex w-full shrink-0 flex-col justify-between overflow-hidden rounded-t-lg bg-gradient-to-br from-[#F53003] via-[#d92600] to-[#1b1b18] p-8 text-white lg:mb-0 lg:-ml-px lg:w-[400px] lg:rounded-t-none lg:rounded-r-lg">
                <div class="space-y-2">
                    <span class="inline-flex items-center rounded-full bg-white/15 px-3 py-1 text-xs font-medium backdrop-blur-xs">
                        Full-Stack Workspace
                    </span>
                    <h2 class="font-serif text-3xl leading-tight">
                        Fast Go runtime.<br />Reactive Svelte UI.
                    </h2>
                </div>

                <div class="mt-8 grid grid-cols-2 gap-2.5 text-xs">
                    <div class="rounded-lg border border-white/15 bg-black/20 p-3 backdrop-blur-xs">
                        <p class="text-white/65">Backend</p>
                        <p class="mt-0.5 font-semibold">Go 1.27 + Laravel</p>
                    </div>
                    <div class="rounded-lg border border-white/15 bg-black/20 p-3 backdrop-blur-xs">
                        <p class="text-white/65">Frontend</p>
                        <p class="mt-0.5 font-semibold">Svelte 5 + Inertia</p>
                    </div>
                    <div class="rounded-lg border border-white/15 bg-black/20 p-3 backdrop-blur-xs">
                        <p class="text-white/65">Database</p>
                        <p class="mt-0.5 font-semibold">PostgreSQL 16</p>
                    </div>
                    <div class="rounded-lg border border-white/15 bg-black/20 p-3 backdrop-blur-xs">
                        <p class="text-white/65">Auth</p>
                        <p class="mt-0.5 font-semibold">Session + Policies</p>
                    </div>
                </div>
            </div>
        </main>
    </div>
</div>
