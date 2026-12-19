<script lang="ts">
    import { Form, Link, router, usePage } from '@inertiajs/svelte';
    import { echoIsConfigured, useConnectionStatus } from '@laravel/echo-svelte';
    import type { Snippet } from 'svelte';
    import CommandPalette from '@/components/CommandPalette.svelte';
    import KeyboardShortcutsModal from '@/components/KeyboardShortcutsModal.svelte';
    import LargoLogo from '@/components/LargoLogo.svelte';
    import NotificationBell from '@/components/NotificationBell.svelte';
    import ThemeToggle from '@/components/ThemeToggle.svelte';
    import {
        openCommandPalette,
        openShortcutsModal,
        toggleCommandPalette,
        toggleShortcutsModal,
        triggerNewTask,
    } from '@/lib/shortcuts';
    import { sidebarCollapsed, toggleSidebar } from '@/lib/sidebar';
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
    let isOffline = $state(typeof navigator !== 'undefined' ? !navigator.onLine : false);
    let pendingChord = false;
    let chordTimer: number | undefined;

    $effect(() => {
        if (typeof window === 'undefined') return;
        const onOnline = () => {
            isOffline = false;
        };
        const onOffline = () => {
            isOffline = true;
        };
        window.addEventListener('online', onOnline);
        window.addEventListener('offline', onOffline);
        return () => {
            window.removeEventListener('online', onOnline);
            window.removeEventListener('offline', onOffline);
        };
    });

    const user = $derived(page.props.auth?.user ?? null);
    const brandName = $derived(page.props.name || 'Largo');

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

    const features = $derived(page.props.features ?? {});
    const workspaces = $derived(page.props.workspaces ?? []);
    const currentWorkspaceId = $derived(page.props.current_workspace_id ?? null);

    function handleWorkspaceSwitch(event: Event) {
        const val = (event.currentTarget as HTMLSelectElement).value;
        router.post(
            '/workspaces/switch',
            { workspace_id: val ? Number(val) : null },
            { preserveScroll: true },
        );
    }

    const navItems = $derived([
        { label: 'Dashboard', href: '/dashboard', active: page.url.startsWith('/dashboard') },
        { label: 'Projects', href: '/projects', active: page.url.startsWith('/projects') },
        { label: 'Workspaces', href: '/workspaces', active: page.url.startsWith('/workspaces') },
        { label: 'Insights', href: '/insights', active: page.url.startsWith('/insights') },
        { label: 'Automations', href: '/automations', active: page.url.startsWith('/automations') },
        { label: 'Templates', href: '/templates', active: page.url.startsWith('/templates') },
        ...(features.project_webhooks !== false
            ? [{ label: 'Webhooks', href: '/webhooks', active: page.url.startsWith('/webhooks') }]
            : []),
        { label: 'Settings', href: '/settings', active: page.url.startsWith('/settings') },
    ]);

    function handleWindowKeydown(event: KeyboardEvent) {
        if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
            event.preventDefault();
            toggleCommandPalette();
            return;
        }

        if (event.key === 'Escape' && mobileMenuOpen) {
            mobileMenuOpen = false;
            return;
        }

        const target = event.target;
        const isEditable =
            target instanceof HTMLElement &&
            (target.tagName === 'INPUT' ||
                target.tagName === 'TEXTAREA' ||
                target.tagName === 'SELECT' ||
                target.isContentEditable);

        if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'b') {
            if (isEditable) {
                return;
            }
            event.preventDefault();
            toggleSidebar();
            return;
        }

        if (isEditable || event.metaKey || event.ctrlKey || event.altKey) {
            return;
        }

        if (document.querySelector('dialog[open]')) {
            return;
        }

        const key = event.key.toLowerCase();

        if (pendingChord) {
            pendingChord = false;
            if (chordTimer) {
                window.clearTimeout(chordTimer);
            }
            if (key === 'd') {
                event.preventDefault();
                router.visit('/dashboard');
                return;
            }
            if (key === 'p') {
                event.preventDefault();
                router.visit('/projects');
                return;
            }
            if (key === 'i') {
                event.preventDefault();
                router.visit('/insights');
                return;
            }
            if (key === 'a') {
                event.preventDefault();
                router.visit('/automations');
                return;
            }
            if (key === 't') {
                event.preventDefault();
                router.visit('/templates');
                return;
            }
            if (key === 'o') {
                event.preventDefault();
                router.visit('/workspaces');
                return;
            }
            if (key === 'w' && features.project_webhooks !== false) {
                event.preventDefault();
                router.visit('/webhooks');
                return;
            }
            if (key === 's') {
                event.preventDefault();
                router.visit('/settings');
                return;
            }
        }

        if (key === 'g') {
            pendingChord = true;
            if (chordTimer) {
                window.clearTimeout(chordTimer);
            }
            chordTimer = window.setTimeout(() => {
                pendingChord = false;
            }, 900);
            return;
        }

        if (event.key === '?') {
            event.preventDefault();
            toggleShortcutsModal();
            return;
        }

        if (key === 'n') {
            event.preventDefault();
            triggerNewTask(page.url, (url) => router.visit(url));
        }
    }
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<svelte:head>
    <title>{title} — {brandName}</title>
</svelte:head>

<div class="min-h-screen bg-slate-50/70 text-zinc-900 dark:bg-[#09090B] dark:text-[#EDEDEC]">
    {#if mobileMenuOpen}
        <button
            type="button"
            aria-label="Close navigation"
            onclick={() => (mobileMenuOpen = false)}
            class="fixed inset-0 z-40 bg-zinc-950/50 backdrop-blur-xs lg:hidden"
        ></button>
    {/if}

    <aside
        id="workspace-sidebar"
        aria-label="Workspace navigation"
        class={`fixed inset-y-0 left-0 z-50 flex w-72 flex-col border-r border-zinc-200/80 bg-white transition-[transform,width] duration-200 ease-out lg:translate-x-0 dark:border-zinc-800/80 dark:bg-[#0E0E10] ${
            $sidebarCollapsed ? 'lg:w-[72px]' : 'lg:w-64'
        } ${mobileMenuOpen ? 'translate-x-0' : '-translate-x-full'}`}
    >
        <div
            class={`flex h-16 items-center justify-between border-b border-zinc-200/80 px-5 dark:border-zinc-800/80 ${
                $sidebarCollapsed ? 'lg:justify-center lg:px-0' : ''
            }`}
        >
            <Link
                href="/dashboard"
                title={brandName}
                class="min-w-0 rounded-lg font-semibold tracking-tight text-zinc-900 focus:ring-2 focus:ring-indigo-500/30 focus:outline-none dark:text-zinc-100"
            >
                <span class={$sidebarCollapsed ? 'lg:hidden' : 'inline-flex'}>
                    <LargoLogo size="sm" name={brandName} />
                </span>
                {#if $sidebarCollapsed}
                    <span class="hidden lg:inline-flex">
                        <LargoLogo size="sm" name={brandName} showWordmark={false} />
                    </span>
                {/if}
            </Link>
            <button
                type="button"
                onclick={() => (mobileMenuOpen = false)}
                class="rounded-md p-1.5 text-zinc-500 hover:bg-zinc-100 lg:hidden dark:text-zinc-400 dark:hover:bg-zinc-800"
                aria-label="Close navigation"
            >
                <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                    <path d="M6.28 5.22a.75.75 0 0 0-1.06 1.06L8.94 10l-3.72 3.72a.75.75 0 1 0 1.06 1.06L10 11.06l3.72 3.72a.75.75 0 1 0 1.06-1.06L11.06 10l3.72-3.72a.75.75 0 0 0-1.06-1.06L10 8.94 6.28 5.22Z" />
                </svg>
            </button>
        </div>

        <nav class={`flex-1 space-y-1.5 p-3.5 ${$sidebarCollapsed ? 'lg:px-2.5' : ''}`}>
            {#if user && workspaces.length > 0 && !$sidebarCollapsed}
                <div class="mb-3 px-1">
                    <label for="sidebar-workspace-switcher" class="sr-only">Switch workspace</label>
                    <select
                        id="sidebar-workspace-switcher"
                        aria-label="Active workspace"
                        value={currentWorkspaceId ? String(currentWorkspaceId) : ''}
                        onchange={handleWorkspaceSwitch}
                        class="w-full rounded-xl border border-zinc-200 bg-zinc-50 px-2.5 py-2 text-xs font-medium text-zinc-800 focus:border-indigo-500 focus:outline-none dark:border-zinc-700/80 dark:bg-zinc-900 dark:text-zinc-200"
                    >
                        <option value="">All Workspaces</option>
                        {#each workspaces as ws (ws.id)}
                            <option value={String(ws.id)}>{ws.name}</option>
                        {/each}
                    </select>
                </div>
            {/if}

            <p
                class={`mb-2 px-2.5 text-[11px] font-semibold tracking-wider text-zinc-400 uppercase dark:text-zinc-500 ${
                    $sidebarCollapsed ? 'lg:hidden' : ''
                }`}
            >
                Workspace
            </p>
            {#if $sidebarCollapsed}
                <div class="mx-2 mb-2 hidden border-t border-zinc-200/80 lg:block dark:border-zinc-800/80"></div>
            {/if}

            {#each navItems as item (item.href)}
                <Link
                    href={item.href}
                    title={item.label}
                    aria-label={item.label}
                    aria-current={item.active ? 'page' : undefined}
                    onclick={() => (mobileMenuOpen = false)}
                    class={`group relative flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition ${
                        $sidebarCollapsed ? 'lg:justify-center lg:px-0' : ''
                    } ${
                        item.active
                            ? 'bg-indigo-50 text-indigo-700 ring-1 ring-indigo-500/15 ring-inset dark:bg-indigo-500/15 dark:text-indigo-300 dark:ring-indigo-400/20'
                            : 'text-zinc-600 hover:bg-zinc-100/90 hover:text-zinc-900 dark:text-zinc-400 dark:hover:bg-zinc-800/70 dark:hover:text-zinc-100'
                    }`}
                >
                    {#if item.href === '/dashboard'}
                        <svg class="h-4.5 w-4.5 shrink-0" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                            <path d="M2 4.75A2.75 2.75 0 0 1 4.75 2h2.5A2.75 2.75 0 0 1 10 4.75v2.5A2.75 2.75 0 0 1 7.25 10h-2.5A2.75 2.75 0 0 1 2 7.25v-2.5ZM10 12.75A2.75 2.75 0 0 1 12.75 10h2.5A2.75 2.75 0 0 1 18 12.75v2.5A2.75 2.75 0 0 1 15.25 18h-2.5A2.75 2.75 0 0 1 10 15.25v-2.5ZM2 12.75A2.75 2.75 0 0 1 4.75 10h2.5A2.75 2.75 0 0 1 10 12.75v2.5A2.75 2.75 0 0 1 7.25 18h-2.5A2.75 2.75 0 0 1 2 15.25v-2.5ZM10 4.75A2.75 2.75 0 0 1 12.75 2h2.5A2.75 2.75 0 0 1 18 4.75v2.5A2.75 2.75 0 0 1 15.25 10h-2.5A2.75 2.75 0 0 1 10 7.25v-2.5Z" />
                        </svg>
                    {:else if item.href === '/projects'}
                        <svg class="h-4.5 w-4.5 shrink-0" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                            <path d="M3.75 3A1.75 1.75 0 0 0 2 4.75v3.26a3.235 3.235 0 0 1 1.75-.51h12.5c.644 0 1.245.188 1.75.51V6.75A1.75 1.75 0 0 0 16.25 5h-4.836a.25.25 0 0 1-.177-.073L9.823 3.513A1.75 1.75 0 0 0 8.586 3H3.75ZM3.75 9A1.75 1.75 0 0 0 2 10.75v4.5c0 .966.784 1.75 1.75 1.75h12.5A1.75 1.75 0 0 0 18 15.25v-4.5A1.75 1.75 0 0 0 16.25 9H3.75Z" />
                        </svg>
                    {:else if item.href === '/workspaces'}
                        <svg class="h-4.5 w-4.5 shrink-0" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                            <path d="M7 8a3 3 0 1 0 0-6 3 3 0 0 0 0 6ZM14.5 9a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5ZM1.615 16.428a1.224 1.224 0 0 1-.569-1.175 6.002 6.002 0 0 1 11.908 0c.058.467-.172.92-.57 1.174A9.953 9.953 0 0 1 7 18a9.953 9.953 0 0 1-5.385-1.572ZM14.5 16h-.106c.07-.297.088-.611.048-.933a7.47 7.47 0 0 0-1.588-3.755 4.502 4.502 0 0 1 5.874 2.636.818.818 0 0 1-.36.98A7.465 7.465 0 0 1 14.5 16Z" />
                        </svg>
                    {:else if item.href === '/insights'}
                        <svg class="h-4.5 w-4.5 shrink-0" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                            <path d="M15.5 2A1.5 1.5 0 0 0 14 3.5v13a1.5 1.5 0 0 0 3 0v-13A1.5 1.5 0 0 0 15.5 2ZM10 7a1.5 1.5 0 0 0-1.5 1.5v8a1.5 1.5 0 0 0 3 0v-8A1.5 1.5 0 0 0 10 7ZM4.5 11A1.5 1.5 0 0 0 3 12.5v4a1.5 1.5 0 0 0 3 0v-4A1.5 1.5 0 0 0 4.5 11Z" />
                        </svg>
                    {:else if item.href === '/automations'}
                        <svg class="h-4.5 w-4.5 shrink-0" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                            <path d="M11.983 1.907a.75.75 0 0 0-1.292-.657l-8.5 9.5A.75.75 0 0 0 2.75 12h6.572l-1.305 6.093a.75.75 0 0 0 1.292.657l8.5-9.5A.75.75 0 0 0 17.25 8h-6.572l1.305-6.093Z" />
                        </svg>
                    {:else if item.href === '/templates'}
                        <svg class="h-4.5 w-4.5 shrink-0" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                            <path d="M4.5 2A1.5 1.5 0 0 0 3 3.5v13A1.5 1.5 0 0 0 4.5 18h11a1.5 1.5 0 0 0 1.5-1.5V7.621a1.5 1.5 0 0 0-.44-1.06l-4.12-4.122A1.5 1.5 0 0 0 11.378 2H4.5Zm2.25 8.5a.75.75 0 0 0 0 1.5h6.5a.75.75 0 0 0 0-1.5h-6.5Zm0 3a.75.75 0 0 0 0 1.5h6.5a.75.75 0 0 0 0-1.5h-6.5Z" />
                        </svg>
                    {:else if item.href === '/webhooks'}
                        <svg class="h-4.5 w-4.5 shrink-0" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                            <path d="M12.232 4.232a2.5 2.5 0 0 1 3.536 3.536l-1.225 1.224a.75.75 0 0 0 1.061 1.06l1.224-1.224a4 4 0 0 0-5.656-5.656l-3 3a4 4 0 0 0 .225 5.865.75.75 0 0 0 .977-1.138 2.5 2.5 0 0 1-.142-3.667l3-3Z" />
                            <path d="M11.603 7.963a.75.75 0 0 0-.977 1.138 2.5 2.5 0 0 1 .142 3.667l-3 3a2.5 2.5 0 0 1-3.536-3.536l1.225-1.224a.75.75 0 0 0-1.061-1.06l-1.224 1.224a4 4 0 1 0 5.656 5.656l3-3a4 4 0 0 0-.225-5.865Z" />
                        </svg>
                    {:else}
                        <svg class="h-4.5 w-4.5 shrink-0" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                            <path
                                fill-rule="evenodd"
                                d="M7.84 1.804A1 1 0 0 1 8.82 1h2.36a1 1 0 0 1 .98.804l.331 1.652a6.993 6.993 0 0 1 1.929 1.115l1.598-.54a1 1 0 0 1 1.186.447l1.18 2.044a1 1 0 0 1-.205 1.251l-1.267 1.113a7.047 7.047 0 0 1 0 2.228l1.267 1.113a1 1 0 0 1 .206 1.25l-1.18 2.045a1 1 0 0 1-1.187.447l-1.598-.54a6.993 6.993 0 0 1-1.929 1.115l-.33 1.652a1 1 0 0 1-.98.804H8.82a1 1 0 0 1-.98-.804l-.331-1.652a6.993 6.993 0 0 1-1.929-1.115l-1.598.54a1 1 0 0 1-1.186-.447l-1.18-2.044a1 1 0 0 1 .205-1.251l1.267-1.114a7.05 7.05 0 0 1 0-2.227L1.821 7.773a1 1 0 0 1-.206-1.25l1.18-2.045a1 1 0 0 1 1.187-.447l1.598.54A6.992 6.992 0 0 1 7.51 3.456l.33-1.652ZM10 13a3 3 0 1 0 0-6 3 3 0 0 0 0 6Z"
                                clip-rule="evenodd"
                            />
                        </svg>
                    {/if}

                    <span class={$sidebarCollapsed ? 'lg:hidden' : ''}>{item.label}</span>

                    {#if $sidebarCollapsed}
                        <span
                            role="tooltip"
                            class="pointer-events-none absolute left-full z-50 ml-3 hidden rounded-lg border border-zinc-200 bg-zinc-900 px-2.5 py-1 text-xs font-medium whitespace-nowrap text-white opacity-0 shadow-lg transition-opacity group-hover:opacity-100 lg:block dark:border-zinc-700 dark:bg-zinc-800"
                        >
                            {item.label}
                        </span>
                    {/if}
                </Link>
            {/each}
        </nav>

        {#if user}
            <div
                class={`border-t border-zinc-200/80 p-3.5 dark:border-zinc-800/80 ${
                    $sidebarCollapsed ? 'lg:flex lg:flex-col lg:items-center lg:gap-2.5 lg:px-2.5' : ''
                }`}
            >
                <div
                    class={`mb-3 flex items-center gap-3 ${$sidebarCollapsed ? 'lg:mb-0 lg:justify-center' : ''}`}
                    title={$sidebarCollapsed ? `${user.name} (${user.email})` : undefined}
                >
                    <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-indigo-600 to-violet-600 text-xs font-semibold text-white shadow-xs">
                        {initials}
                    </div>
                    <div class={`min-w-0 flex-1 ${$sidebarCollapsed ? 'lg:hidden' : ''}`}>
                        <p class="truncate text-sm font-medium text-zinc-900 dark:text-zinc-100">{user.name}</p>
                        <p class="truncate text-xs text-zinc-500 dark:text-zinc-400">{user.email}</p>
                    </div>
                </div>
                <Form action="/logout" method="post" class={$sidebarCollapsed ? 'w-full lg:w-auto' : 'w-full'}>
                    {#snippet children({ processing })}
                        <button
                            type="submit"
                            disabled={processing}
                            title="Sign out"
                            aria-label="Sign out"
                            class={`flex w-full items-center justify-center gap-2 rounded-xl border border-zinc-200 bg-white px-3 py-1.5 text-xs font-medium text-zinc-700 transition hover:bg-zinc-50 disabled:opacity-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-300 dark:hover:bg-zinc-800 ${
                                $sidebarCollapsed ? 'lg:h-9 lg:w-9 lg:px-0' : ''
                            }`}
                        >
                            <svg class="h-4 w-4 shrink-0" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                                <path
                                    fill-rule="evenodd"
                                    d="M3 4.25A2.25 2.25 0 0 1 5.25 2h5.5A2.25 2.25 0 0 1 13 4.25v2a.75.75 0 0 1-1.5 0v-2a.75.75 0 0 0-.75-.75h-5.5a.75.75 0 0 0-.75.75v11.5c0 .414.336.75.75.75h5.5a.75.75 0 0 0 .75-.75v-2a.75.75 0 0 1 1.5 0v2A2.25 2.25 0 0 1 10.75 18h-5.5A2.25 2.25 0 0 1 3 15.75V4.25Z"
                                    clip-rule="evenodd"
                                />
                                <path
                                    fill-rule="evenodd"
                                    d="M19 10a.75.75 0 0 0-.75-.75H8.704l1.048-.943a.75.75 0 1 0-1.004-1.114l-2.5 2.25a.75.75 0 0 0 0 1.114l2.5 2.25a.75.75 0 1 0 1.004-1.114l-1.048-.943h9.546A.75.75 0 0 0 19 10Z"
                                    clip-rule="evenodd"
                                />
                            </svg>
                            <span class={$sidebarCollapsed ? 'lg:hidden' : ''}>
                                {processing ? 'Signing out...' : 'Sign out'}
                            </span>
                        </button>
                    {/snippet}
                </Form>
            </div>
        {/if}
    </aside>

    <div
        class={`flex min-h-screen flex-col lg:transition-[padding-left] lg:duration-200 lg:ease-out ${
            $sidebarCollapsed ? 'lg:pl-[72px]' : 'lg:pl-64'
        }`}
    >
        <header class="sticky top-0 z-30 border-b border-zinc-200/80 bg-white/85 backdrop-blur-md dark:border-zinc-800/80 dark:bg-[#0E0E10]/85">
            <div class="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4 sm:px-6 lg:px-8">
                <div class="flex min-w-0 items-center gap-3">
                    <button
                        type="button"
                        onclick={() => (mobileMenuOpen = true)}
                        class="rounded-lg border border-zinc-200 p-2 text-zinc-600 hover:bg-zinc-100 lg:hidden dark:border-zinc-700 dark:text-zinc-300 dark:hover:bg-zinc-800"
                        aria-label="Open navigation"
                    >
                        <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                            <path
                                fill-rule="evenodd"
                                d="M2 4.75A.75.75 0 0 1 2.75 4h14.5a.75.75 0 0 1 0 1.5H2.75A.75.75 0 0 1 2 4.75ZM2 10a.75.75 0 0 1 .75-.75h14.5a.75.75 0 0 1 0 1.5H2.75A.75.75 0 0 1 2 10Zm0 5.25a.75.75 0 0 1 .75-.75h14.5a.75.75 0 0 1 0 1.5H2.75a.75.75 0 0 1-.75-.75Z"
                                clip-rule="evenodd"
                            />
                        </svg>
                    </button>

                    <button
                        type="button"
                        onclick={toggleSidebar}
                        aria-expanded={!$sidebarCollapsed}
                        aria-controls="workspace-sidebar"
                        aria-label={$sidebarCollapsed ? 'Expand sidebar' : 'Collapse sidebar'}
                        title={$sidebarCollapsed ? 'Expand sidebar (⌘B)' : 'Collapse sidebar (⌘B)'}
                        class="hidden rounded-lg border border-zinc-200 bg-white p-1.5 text-zinc-600 shadow-2xs transition hover:border-zinc-300 hover:bg-zinc-50 hover:text-zinc-900 focus:ring-2 focus:ring-indigo-500/30 focus:outline-none lg:inline-flex dark:border-zinc-700/80 dark:bg-zinc-900 dark:text-zinc-300 dark:hover:border-zinc-600 dark:hover:bg-zinc-800 dark:hover:text-zinc-100"
                    >
                        <svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                            <rect x="3" y="4" width="18" height="16" rx="3" />
                            <path d="M9 4v16" />
                            {#if $sidebarCollapsed}
                                <path d="m14 9 3 3-3 3" stroke-linecap="round" stroke-linejoin="round" />
                            {:else}
                                <path d="m16 9-3 3 3 3" stroke-linecap="round" stroke-linejoin="round" />
                            {/if}
                        </svg>
                    </button>

                    <div class="hidden h-5 w-px bg-zinc-200 lg:block dark:bg-zinc-800" aria-hidden="true"></div>

                    <div class="min-w-0">
                        <h1 class="truncate text-lg font-semibold tracking-tight">{title}</h1>
                        {#if description}
                            <p class="hidden truncate text-xs text-zinc-500 sm:block dark:text-zinc-400">{description}</p>
                        {/if}
                    </div>
                </div>

                <div class="flex shrink-0 items-center gap-2">
                    {#if user}
                        <button
                            type="button"
                            onclick={() => openCommandPalette()}
                            title="Quick search & commands (⌘K)"
                            aria-label="Open command palette"
                            class="inline-flex items-center gap-2 rounded-lg border border-zinc-200 bg-zinc-50/80 px-2.5 py-1.5 text-xs font-medium text-zinc-600 shadow-2xs transition hover:border-zinc-300 hover:bg-white hover:text-zinc-900 focus:ring-2 focus:ring-indigo-500/30 focus:outline-none dark:border-zinc-700/80 dark:bg-zinc-900 dark:text-zinc-300 dark:hover:border-zinc-600 dark:hover:bg-zinc-800 dark:hover:text-zinc-100"
                        >
                            <svg class="h-3.5 w-3.5 text-zinc-400" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                                <path
                                    fill-rule="evenodd"
                                    d="M9 3.5a5.5 5.5 0 1 0 0 11 5.5 5.5 0 0 0 0-11ZM2 9a7 7 0 1 1 12.452 4.391l3.328 3.329a.75.75 0 1 1-1.06 1.06l-3.329-3.328A7 7 0 0 1 2 9Z"
                                    clip-rule="evenodd"
                                />
                            </svg>
                            <span class="hidden md:inline">Search</span>
                            <kbd class="hidden rounded border border-zinc-200 bg-white px-1 py-0.5 font-mono text-[10px] text-zinc-500 sm:inline dark:border-zinc-700 dark:bg-zinc-800 dark:text-zinc-400">
                                ⌘K
                            </kbd>
                        </button>

                        <button
                            type="button"
                            onclick={() => openShortcutsModal()}
                            title="Keyboard shortcuts (?)"
                            aria-label="Keyboard shortcuts"
                            class="hidden rounded-lg border border-zinc-200 bg-white px-2 py-1.5 text-xs font-semibold text-zinc-600 shadow-2xs transition hover:border-zinc-300 hover:bg-zinc-50 hover:text-zinc-900 focus:ring-2 focus:ring-indigo-500/30 focus:outline-none sm:inline-flex dark:border-zinc-700/80 dark:bg-zinc-900 dark:text-zinc-300 dark:hover:border-zinc-600 dark:hover:bg-zinc-800 dark:hover:text-zinc-100"
                        >
                            ?
                        </button>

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
                    <ThemeToggle />
                    {#if user}
                        <NotificationBell />
                    {/if}
                    {#if actions}
                        {@render actions()}
                    {/if}
                </div>
            </div>
        </header>

        <main class="mx-auto w-full max-w-6xl flex-1 px-4 py-6 sm:px-6 lg:px-8">
            {#if isOffline}
                <div
                    role="status"
                    class="mb-4 flex items-center justify-between gap-3 rounded-xl border border-amber-300 bg-amber-50 px-4 py-2.5 text-xs font-medium text-amber-900 dark:border-amber-800/70 dark:bg-amber-950/50 dark:text-amber-200"
                >
                    <span>You&apos;re currently offline. Live sync and changes will resume once reconnected.</span>
                </div>
            {/if}

            {#if user && !user.email_verified_at}
                <div class="mb-5 flex flex-col justify-between gap-3 rounded-2xl border border-amber-200/90 bg-amber-50/90 px-4 py-3 text-xs text-amber-900 sm:flex-row sm:items-center dark:border-amber-900/50 dark:bg-amber-950/35 dark:text-amber-200">
                    <div class="flex items-center gap-2.5">
                        <span class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-amber-200/70 text-amber-800 dark:bg-amber-900/60 dark:text-amber-200">
                            !
                        </span>
                        <span>
                            Verify <strong class="font-semibold">{user.email}</strong> to enable API access tokens and security notices.
                        </span>
                    </div>
                    <div class="flex shrink-0 items-center gap-2">
                        <Link
                            href="/email/verify"
                            class="rounded-lg px-2.5 py-1 font-medium text-amber-800 underline underline-offset-2 hover:text-amber-950 dark:text-amber-200 dark:hover:text-white"
                        >
                            Details
                        </Link>
                        <Form action="/email/verification-notification" method="post" options={{ preserveScroll: true }}>
                            {#snippet children({ processing })}
                                <button
                                    type="submit"
                                    disabled={processing}
                                    class="rounded-lg bg-amber-700 px-3 py-1 font-medium text-white shadow-2xs transition hover:bg-amber-600 disabled:opacity-50"
                                >
                                    {processing ? 'Sending...' : 'Resend link'}
                                </button>
                            {/snippet}
                        </Form>
                    </div>
                </div>
            {/if}

            {@render children()}
        </main>
    </div>

    {#if user}
        <CommandPalette />
        <KeyboardShortcutsModal />
    {/if}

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
