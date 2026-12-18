<script lang="ts">
    import { Form, Link, usePage } from '@inertiajs/svelte';
    import { echoIsConfigured, useConnectionStatus } from '@laravel/echo-svelte';
    import type { Snippet } from 'svelte';
    import type { SharedProps } from '@/types';

    interface Props {
        title: string;
        description?: string;
        actions?: Snippet;
        children: Snippet;
    }

    let { title, description, actions, children }: Props = $props();
    const page = usePage<SharedProps>();

    let mobileMenuOpen = $state(false);
    let dismissedFlash = $state<string | null>(null);

    const user = $derived(page.props.auth?.user ?? null);

    const getConnectionStatus = echoIsConfigured()
        ? useConnectionStatus()
        : () => 'disconnected' as const;
    const connectionStatus = $derived(getConnectionStatus());

    const rawToast = $derived(
        typeof page.flash?.toast === 'string'
            ? page.flash.toast
            : typeof page.props.status === 'string'
              ? page.props.status
              : null,
    );

    const toastMessage = $derived(rawToast && rawToast !== dismissedFlash ? rawToast : null);

    $effect(() => {
        if (!rawToast) {
            return;
        }
        dismissedFlash = null;
        const timer = window.setTimeout(() => {
            dismissedFlash = rawToast;
        }, 4500);
        return () => window.clearTimeout(timer);
    });

    const initials = $derived(
        (user?.name ?? 'U')
            .split(' ')
            .filter(Boolean)
            .slice(0, 2)
            .map((part) => part[0]?.toUpperCase() ?? '')
            .join(''),
    );

    const navItems = $derived([
        { label: 'Dashboard', href: '/dashboard', active: page.url.startsWith('/dashboard') },
        { label: 'Projects', href: '/projects', active: page.url.startsWith('/projects') },
        { label: 'Settings', href: '/settings', active: page.url.startsWith('/settings') },
    ]);
</script>

<svelte:head>
    <title>{title}</title>
</svelte:head>

<div class="min-h-screen bg-zinc-50 text-zinc-900 dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
    {#if mobileMenuOpen}
        <button
            type="button"
            aria-label="Close navigation"
            onclick={() => (mobileMenuOpen = false)}
            class="fixed inset-0 z-40 bg-zinc-950/50 backdrop-blur-xs lg:hidden"
        ></button>
    {/if}

    <aside
        class={`fixed inset-y-0 left-0 z-50 flex w-64 flex-col border-r border-zinc-200 bg-white transition-transform duration-200 lg:translate-x-0 dark:border-zinc-800 dark:bg-[#121211] ${
            mobileMenuOpen ? 'translate-x-0' : '-translate-x-full'
        }`}
    >
        <div class="flex h-16 items-center justify-between border-b border-zinc-200 px-5 dark:border-zinc-800">
            <Link href="/dashboard" class="flex items-center gap-2.5 font-semibold tracking-tight">
                <span class="flex h-7 w-7 items-center justify-center rounded-lg bg-[#F53003] text-xs font-bold text-white shadow-xs">
                    L
                </span>
                <span class="truncate text-sm">{page.props.name || 'Laravel Go'}</span>
            </Link>
            <button
                type="button"
                onclick={() => (mobileMenuOpen = false)}
                class="rounded-md p-1.5 text-zinc-500 hover:bg-zinc-100 lg:hidden dark:text-zinc-400 dark:hover:bg-zinc-800"
                aria-label="Close navigation"
            >
                <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                    <path d="M6.28 5.22a.75.75 0 0 0-1.06 1.06L8.94 10l-3.72 3.72a.75.75 0 1 0 1.06 1.06L10 11.06l3.72 3.72a.75.75 0 1 0 1.06-1.06L11.06 10l3.72-3.72a.75.75 0 0 0-1.06-1.06L10 8.94 6.28 5.22Z" />
                </svg>
            </button>
        </div>

        <nav class="flex-1 space-y-1 p-4">
            <p class="mb-2 px-2.5 text-[11px] font-semibold tracking-wider text-zinc-400 uppercase dark:text-zinc-500">
                Workspace
            </p>
            {#each navItems as item (item.href)}
                <Link
                    href={item.href}
                    onclick={() => (mobileMenuOpen = false)}
                    class={`flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition ${
                        item.active
                            ? 'bg-zinc-900 text-white dark:bg-zinc-100 dark:text-zinc-900'
                            : 'text-zinc-600 hover:bg-zinc-100 hover:text-zinc-900 dark:text-zinc-400 dark:hover:bg-zinc-800/70 dark:hover:text-zinc-100'
                    }`}
                >
                    {#if item.href === '/dashboard'}
                        <svg class="h-4 w-4 shrink-0" viewBox="0 0 20 20" fill="currentColor">
                            <path d="M2 4.75A2.75 2.75 0 0 1 4.75 2h2.5A2.75 2.75 0 0 1 10 4.75v2.5A2.75 2.75 0 0 1 7.25 10h-2.5A2.75 2.75 0 0 1 2 7.25v-2.5ZM10 12.75A2.75 2.75 0 0 1 12.75 10h2.5A2.75 2.75 0 0 1 18 12.75v2.5A2.75 2.75 0 0 1 15.25 18h-2.5A2.75 2.75 0 0 1 10 15.25v-2.5ZM2 12.75A2.75 2.75 0 0 1 4.75 10h2.5A2.75 2.75 0 0 1 10 12.75v2.5A2.75 2.75 0 0 1 7.25 18h-2.5A2.75 2.75 0 0 1 2 15.25v-2.5ZM10 4.75A2.75 2.75 0 0 1 12.75 2h2.5A2.75 2.75 0 0 1 18 4.75v2.5A2.75 2.75 0 0 1 15.25 10h-2.5A2.75 2.75 0 0 1 10 7.25v-2.5Z" />
                        </svg>
                    {:else if item.href === '/projects'}
                        <svg class="h-4 w-4 shrink-0" viewBox="0 0 20 20" fill="currentColor">
                            <path d="M3.75 3A1.75 1.75 0 0 0 2 4.75v3.26a3.235 3.235 0 0 1 1.75-.51h12.5c.644 0 1.245.188 1.75.51V6.75A1.75 1.75 0 0 0 16.25 5h-4.836a.25.25 0 0 1-.177-.073L9.823 3.513A1.75 1.75 0 0 0 8.586 3H3.75ZM3.75 9A1.75 1.75 0 0 0 2 10.75v4.5c0 .966.784 1.75 1.75 1.75h12.5A1.75 1.75 0 0 0 18 15.25v-4.5A1.75 1.75 0 0 0 16.25 9H3.75Z" />
                        </svg>
                    {:else}
                        <svg class="h-4 w-4 shrink-0" viewBox="0 0 20 20" fill="currentColor">
                            <path
                                fill-rule="evenodd"
                                d="M7.84 1.804A1 1 0 0 1 8.82 1h2.36a1 1 0 0 1 .98.804l.331 1.652a6.993 6.993 0 0 1 1.929 1.115l1.598-.54a1 1 0 0 1 1.186.447l1.18 2.044a1 1 0 0 1-.205 1.251l-1.267 1.113a7.047 7.047 0 0 1 0 2.228l1.267 1.113a1 1 0 0 1 .206 1.25l-1.18 2.045a1 1 0 0 1-1.187.447l-1.598-.54a6.993 6.993 0 0 1-1.929 1.115l-.33 1.652a1 1 0 0 1-.98.804H8.82a1 1 0 0 1-.98-.804l-.331-1.652a6.993 6.993 0 0 1-1.929-1.115l-1.598.54a1 1 0 0 1-1.186-.447l-1.18-2.044a1 1 0 0 1 .205-1.251l1.267-1.114a7.05 7.05 0 0 1 0-2.227L1.821 7.773a1 1 0 0 1-.206-1.25l1.18-2.045a1 1 0 0 1 1.187-.447l1.598.54A6.992 6.992 0 0 1 7.51 3.456l.33-1.652ZM10 13a3 3 0 1 0 0-6 3 3 0 0 0 0 6Z"
                                clip-rule="evenodd"
                            />
                        </svg>
                    {/if}
                    <span>{item.label}</span>
                </Link>
            {/each}
        </nav>

        {#if user}
            <div class="border-t border-zinc-200 p-4 dark:border-zinc-800">
                <div class="mb-3 flex items-center gap-3">
                    <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-zinc-900 text-xs font-semibold text-white dark:bg-zinc-100 dark:text-zinc-900">
                        {initials}
                    </div>
                    <div class="min-w-0 flex-1">
                        <p class="truncate text-sm font-medium">{user.name}</p>
                        <p class="truncate text-xs text-zinc-500 dark:text-zinc-400">{user.email}</p>
                    </div>
                </div>
                <Form action="/logout" method="post">
                    {#snippet children({ processing })}
                        <button
                            type="submit"
                            disabled={processing}
                            class="flex w-full items-center justify-center gap-2 rounded-lg border border-zinc-200 bg-white px-3 py-1.5 text-xs font-medium text-zinc-700 transition hover:bg-zinc-50 disabled:opacity-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-300 dark:hover:bg-zinc-800"
                        >
                            {processing ? 'Signing out...' : 'Sign out'}
                        </button>
                    {/snippet}
                </Form>
            </div>
        {/if}
    </aside>

    <div class="flex min-h-screen flex-col lg:pl-64">
        <header class="sticky top-0 z-30 border-b border-zinc-200 bg-white/90 backdrop-blur-md dark:border-zinc-800 dark:bg-[#121211]/90">
            <div class="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4 sm:px-6 lg:px-8">
                <div class="flex items-center gap-3">
                    <button
                        type="button"
                        onclick={() => (mobileMenuOpen = true)}
                        class="rounded-lg border border-zinc-200 p-2 text-zinc-600 hover:bg-zinc-100 lg:hidden dark:border-zinc-700 dark:text-zinc-300 dark:hover:bg-zinc-800"
                        aria-label="Open navigation"
                    >
                        <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                            <path
                                fill-rule="evenodd"
                                d="M2 4.75A.75.75 0 0 1 2.75 4h14.5a.75.75 0 0 1 0 1.5H2.75A.75.75 0 0 1 2 4.75ZM2 10a.75.75 0 0 1 .75-.75h14.5a.75.75 0 0 1 0 1.5H2.75A.75.75 0 0 1 2 10Zm0 5.25a.75.75 0 0 1 .75-.75h14.5a.75.75 0 0 1 0 1.5H2.75a.75.75 0 0 1-.75-.75Z"
                                clip-rule="evenodd"
                            />
                        </svg>
                    </button>
                    <div>
                        <h1 class="text-lg font-semibold tracking-tight">{title}</h1>
                        {#if description}
                            <p class="hidden text-xs text-zinc-500 sm:block dark:text-zinc-400">{description}</p>
                        {/if}
                    </div>
                </div>
                <div class="flex items-center gap-2">
                    {#if user}
                        <span
                            title={`WebSocket status: ${connectionStatus}`}
                            class={`hidden items-center gap-1.5 rounded-full border px-2.5 py-1 text-[11px] font-medium sm:inline-flex ${
                                connectionStatus === 'connected'
                                    ? 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-900/60 dark:bg-emerald-950/50 dark:text-emerald-300'
                                    : connectionStatus === 'connecting' || connectionStatus === 'reconnecting'
                                      ? 'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-900/60 dark:bg-amber-950/50 dark:text-amber-300'
                                      : 'border-zinc-200 bg-zinc-100 text-zinc-600 dark:border-zinc-700 dark:bg-zinc-800 dark:text-zinc-400'
                            }`}
                        >
                            <span
                                class={`h-1.5 w-1.5 rounded-full ${
                                    connectionStatus === 'connected'
                                        ? 'animate-pulse bg-emerald-500'
                                        : connectionStatus === 'connecting' || connectionStatus === 'reconnecting'
                                          ? 'bg-amber-500'
                                          : 'bg-zinc-400'
                                }`}
                            ></span>
                            <span>
                                {connectionStatus === 'connected'
                                    ? 'Live'
                                    : connectionStatus === 'connecting' || connectionStatus === 'reconnecting'
                                      ? 'Connecting'
                                      : 'Offline'}
                            </span>
                        </span>
                    {/if}
                    {#if actions}
                        {@render actions()}
                    {/if}
                </div>
            </div>
        </header>

        <main class="mx-auto w-full max-w-6xl flex-1 px-4 py-6 sm:px-6 lg:px-8">
            {@render children()}
        </main>
    </div>

    {#if toastMessage}
        <div
            role="status"
            class="fixed right-5 bottom-5 z-50 flex max-w-sm items-center justify-between gap-3 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900 shadow-lg dark:border-emerald-900/60 dark:bg-emerald-950/90 dark:text-emerald-200"
        >
            <span>{toastMessage}</span>
            <button
                type="button"
                onclick={() => (dismissedFlash = toastMessage)}
                class="rounded-md px-1.5 py-0.5 text-xs font-medium text-emerald-700 hover:bg-emerald-100 dark:text-emerald-300 dark:hover:bg-emerald-900/50"
            >
                Dismiss
            </button>
        </div>
    {/if}
</div>
