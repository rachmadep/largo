<script lang="ts">
    import { Form, Link, router, usePage } from '@inertiajs/svelte';
    import AppLayout from '@/layouts/AppLayout.svelte';
    import { setTheme, systemTheme, themePreference, type ThemePreference } from '@/lib/theme';
    import type { APIToken, ActiveSession, FeatureFlagMeta, SharedProps } from '@/types';

    interface Props {
        tokens?: APIToken[];
        available_abilities?: string[];
        feature_catalog?: FeatureFlagMeta[];
        has_password?: boolean;
        sessions?: ActiveSession[];
    }

    let {
        tokens = [],
        available_abilities = ['read', 'write', 'exports'],
        feature_catalog = [],
        has_password = true,
        sessions = [],
    }: Props = $props();

    let revokingSessionId = $state<string | null>(null);
    let loggingOutOthers = $state(false);
    let unlinkingSocial = $state(false);

    function unlinkSocial() {
        if (!window.confirm('Disconnect your linked social account?')) return;
        unlinkingSocial = true;
        router.delete('/settings/social', {
            preserveScroll: true,
            onFinish: () => {
                unlinkingSocial = false;
            },
        });
    }

    function revokeSession(sessionId: string) {
        revokingSessionId = sessionId;
        router.delete(`/settings/sessions/${encodeURIComponent(sessionId)}`, {
            preserveScroll: true,
            onFinish: () => {
                revokingSessionId = null;
            },
        });
    }

    function logoutOtherSessions() {
        if (!window.confirm('Log out all other active browser sessions?')) return;
        loggingOutOthers = true;
        router.post(
            '/settings/sessions/logout-others',
            {},
            {
                preserveScroll: true,
                onFinish: () => {
                    loggingOutOthers = false;
                },
            },
        );
    }

    function describeUserAgent(ua: string | null): string {
        if (!ua) return 'Unknown device';
        const lower = ua.toLowerCase();
        const browser = lower.includes('edg/')
            ? 'Edge'
            : lower.includes('chrome/')
              ? 'Chrome'
              : lower.includes('firefox/')
                ? 'Firefox'
                : lower.includes('safari/')
                  ? 'Safari'
                  : 'Browser';
        const os = lower.includes('mac os')
            ? 'macOS'
            : lower.includes('windows')
              ? 'Windows'
              : lower.includes('linux')
                ? 'Linux'
                : lower.includes('android')
                  ? 'Android'
                  : lower.includes('iphone') || lower.includes('ipad')
                    ? 'iOS'
                    : 'Unknown OS';
        return `${browser} on ${os}`;
    }

    const page = usePage<SharedProps>();
    const user = $derived(page.props.auth?.user ?? null);
    const activeFeatures = $derived(page.props.features ?? {});
    const createdToken = $derived(
        typeof page.flash?.created_token === 'string' ? page.flash.created_token : null,
    );

    let togglingFeature = $state<string | null>(null);

    function toggleFeature(flagName: string, currentValue: boolean) {
        togglingFeature = flagName;
        router.patch(
            `/settings/features/${flagName}`,
            { enabled: !currentValue },
            {
                preserveScroll: true,
                onFinish: () => {
                    togglingFeature = null;
                },
            },
        );
    }

    let tokenName = $state('');
    let selectedAbilities = $state<string[]>(['read', 'write']);
    let expiresInDays = $state('30');
    let creatingToken = $state(false);
    let tokenErrors = $state<Record<string, string>>({});
    let copiedToken = $state(false);
    let revokingId = $state<number | null>(null);

    function createToken(event: SubmitEvent) {
        event.preventDefault();
        creatingToken = true;
        tokenErrors = {};
        router.post(
            '/settings/tokens',
            {
                name: tokenName,
                abilities: selectedAbilities,
                expires_in_days: Number(expiresInDays),
            },
            {
                preserveScroll: true,
                onSuccess: () => {
                    tokenName = '';
                    selectedAbilities = ['read', 'write'];
                    expiresInDays = '30';
                },
                onError: (errs) => {
                    tokenErrors = errs;
                },
                onFinish: () => {
                    creatingToken = false;
                },
            },
        );
    }

    function toggleAbility(ability: string) {
        if (selectedAbilities.includes(ability)) {
            if (selectedAbilities.length === 1) return;
            selectedAbilities = selectedAbilities.filter((a) => a !== ability);
        } else {
            selectedAbilities = [...selectedAbilities, ability];
        }
    }

    async function copyPlainToken(token: string) {
        if (typeof navigator !== 'undefined' && navigator.clipboard) {
            await navigator.clipboard.writeText(token);
            copiedToken = true;
            window.setTimeout(() => {
                copiedToken = false;
            }, 2200);
        }
    }

    function revokeToken(tok: APIToken) {
        if (!window.confirm(`Revoke API token "${tok.name}"? Any integration using it will immediately stop working.`)) {
            return;
        }
        revokingId = tok.id;
        router.delete(`/settings/tokens/${tok.id}`, {
            preserveScroll: true,
            onFinish: () => {
                revokingId = null;
            },
        });
    }

    function formatShortDate(value: string | null): string {
        if (!value) return 'Never';
        return new Date(value).toLocaleDateString('en-US', {
            month: 'short',
            day: 'numeric',
            year: 'numeric',
        });
    }

    const themeOptions = $derived<
        { id: ThemePreference; label: string; description: string }[]
    >([
        {
            id: 'system',
            label: 'System',
            description: `Matches your device (${$systemTheme === 'dark' ? 'Currently dark' : 'Currently light'})`,
        },
        {
            id: 'light',
            label: 'Light',
            description: 'Crisp high-clarity workspace surface',
        },
        {
            id: 'dark',
            label: 'Dark',
            description: 'Low-glare obsidian indigo surface',
        },
    ]);
</script>

<AppLayout title="Account Settings" description="Manage your appearance, profile information, and password">
    <div class="grid max-w-3xl gap-6">
        <!-- Appearance Card -->
        <section class="rounded-2xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#141413]">
            <div class="mb-5">
                <h2 class="text-base font-semibold tracking-tight">Appearance</h2>
                <p class="mt-1 text-sm text-zinc-500 dark:text-zinc-400">
                    Choose how Largo looks across your devices, or follow your operating system preference.
                </p>
            </div>

            <div class="grid gap-3 sm:grid-cols-3" role="radiogroup" aria-label="Color theme">
                {#each themeOptions as option (option.id)}
                    {@const active = $themePreference === option.id}
                    <button
                        type="button"
                        role="radio"
                        aria-checked={active}
                        onclick={() => setTheme(option.id)}
                        class={`group flex flex-col rounded-xl border p-3 text-left transition focus:ring-2 focus:ring-indigo-500/40 focus:outline-none ${
                            active
                                ? 'border-indigo-500 bg-indigo-50/60 ring-2 ring-indigo-500/20 dark:border-indigo-400 dark:bg-indigo-950/30'
                                : 'border-zinc-200 bg-white hover:border-zinc-300 dark:border-zinc-800 dark:bg-zinc-900/60 dark:hover:border-zinc-700'
                        }`}
                    >
                        <div class="mb-3 flex h-16 w-full overflow-hidden rounded-lg border border-zinc-200/80 dark:border-zinc-700/80">
                            {#if option.id === 'system'}
                                <div class="flex flex-1 flex-col justify-between bg-slate-50 p-2">
                                    <div class="h-1.5 w-8 rounded-full bg-indigo-600"></div>
                                    <div class="space-y-1">
                                        <div class="h-1.5 w-full rounded-full bg-zinc-200"></div>
                                        <div class="h-1.5 w-2/3 rounded-full bg-zinc-200"></div>
                                    </div>
                                </div>
                                <div class="flex flex-1 flex-col justify-between bg-[#0E0E10] p-2">
                                    <div class="h-1.5 w-8 rounded-full bg-sky-400"></div>
                                    <div class="space-y-1">
                                        <div class="h-1.5 w-full rounded-full bg-zinc-700"></div>
                                        <div class="h-1.5 w-2/3 rounded-full bg-zinc-700"></div>
                                    </div>
                                </div>
                            {:else if option.id === 'light'}
                                <div class="flex w-full flex-col justify-between bg-slate-50 p-2.5">
                                    <div class="flex items-center justify-between">
                                        <div class="h-1.5 w-10 rounded-full bg-indigo-600"></div>
                                        <div class="h-2 w-2 rounded-full bg-emerald-500"></div>
                                    </div>
                                    <div class="space-y-1.5">
                                        <div class="h-1.5 w-full rounded-full bg-zinc-200"></div>
                                        <div class="h-1.5 w-3/4 rounded-full bg-zinc-200"></div>
                                    </div>
                                </div>
                            {:else}
                                <div class="flex w-full flex-col justify-between bg-[#0E0E10] p-2.5">
                                    <div class="flex items-center justify-between">
                                        <div class="h-1.5 w-10 rounded-full bg-sky-400"></div>
                                        <div class="h-2 w-2 rounded-full bg-indigo-400"></div>
                                    </div>
                                    <div class="space-y-1.5">
                                        <div class="h-1.5 w-full rounded-full bg-zinc-700"></div>
                                        <div class="h-1.5 w-3/4 rounded-full bg-zinc-700"></div>
                                    </div>
                                </div>
                            {/if}
                        </div>

                        <div class="flex items-center justify-between gap-2">
                            <span class="text-sm font-medium text-zinc-900 dark:text-zinc-100">{option.label}</span>
                            {#if active}
                                <span class="flex h-4 w-4 items-center justify-center rounded-full bg-indigo-600 text-white dark:bg-indigo-500">
                                    <svg class="h-2.5 w-2.5" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                                        <path
                                            fill-rule="evenodd"
                                            d="M16.704 4.153a.75.75 0 0 1 .143 1.052l-8 10.5a.75.75 0 0 1-1.127.075l-4.5-4.5a.75.75 0 0 1 1.06-1.06l3.894 3.893 7.48-9.817a.75.75 0 0 1 1.05-.143Z"
                                            clip-rule="evenodd"
                                        />
                                    </svg>
                                </span>
                            {/if}
                        </div>
                        <p class="mt-0.5 text-xs text-zinc-500 dark:text-zinc-400">{option.description}</p>
                    </button>
                {/each}
            </div>
        </section>

        <!-- Profile Card -->
        <section class="rounded-2xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#141413]">
            <div class="mb-5">
                <h2 class="text-base font-semibold tracking-tight">Profile Information</h2>
                <p class="mt-1 text-sm text-zinc-500 dark:text-zinc-400">
                    Update your account&apos;s display name and email address.
                </p>
            </div>

            <Form
                action="/settings/profile"
                method="patch"
                options={{ preserveScroll: true }}
                class="space-y-4"
            >
                {#snippet children({ errors, processing, recentlySuccessful })}
                    <div>
                        <label
                            for="profile-name"
                            class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300"
                        >
                            Name
                        </label>
                        <input
                            id="profile-name"
                            name="name"
                            type="text"
                            required
                            value={user?.name ?? ''}
                            class="w-full rounded-lg border border-zinc-300 bg-white px-3.5 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                        />
                        {#if errors.name}
                            <p class="mt-1.5 text-xs text-rose-600 dark:text-rose-400">{errors.name}</p>
                        {/if}
                    </div>

                    <div>
                        <div class="mb-1.5 flex items-center justify-between gap-2">
                            <label
                                for="profile-email"
                                class="block text-sm font-medium text-zinc-700 dark:text-zinc-300"
                            >
                                Email
                            </label>
                            {#if user?.email_verified_at}
                                <span class="inline-flex items-center gap-1 rounded-full border border-emerald-200 bg-emerald-50 px-2 py-0.5 text-[11px] font-medium text-emerald-700 dark:border-emerald-900/60 dark:bg-emerald-950/50 dark:text-emerald-300">
                                    Verified
                                </span>
                            {:else}
                                <Link
                                    href="/email/verify"
                                    class="inline-flex items-center gap-1 rounded-full border border-amber-200 bg-amber-50 px-2 py-0.5 text-[11px] font-medium text-amber-700 hover:bg-amber-100 dark:border-amber-900/60 dark:bg-amber-950/50 dark:text-amber-300"
                                >
                                    Unverified · Verify now
                                </Link>
                            {/if}
                        </div>
                        <input
                            id="profile-email"
                            name="email"
                            type="email"
                            required
                            value={user?.email ?? ''}
                            class="w-full rounded-lg border border-zinc-300 bg-white px-3.5 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                        />
                        {#if errors.email}
                            <p class="mt-1.5 text-xs text-rose-600 dark:text-rose-400">{errors.email}</p>
                        {/if}
                    </div>

                    <div class="flex items-center gap-3 pt-1">
                        <button
                            type="submit"
                            disabled={processing}
                            class="rounded-lg bg-zinc-900 px-4 py-2 text-sm font-medium text-white transition hover:bg-zinc-800 disabled:opacity-60 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-white"
                        >
                            {processing ? 'Saving...' : 'Save profile'}
                        </button>
                        {#if recentlySuccessful}
                            <span class="text-xs font-medium text-emerald-600 dark:text-emerald-400">Saved.</span>
                        {/if}
                    </div>
                {/snippet}
            </Form>
        </section>

        <!-- Password Card -->
        <section class="rounded-2xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#141413]">
            <div class="mb-5">
                <h2 class="text-base font-semibold tracking-tight">
                    {has_password ? 'Update Password' : 'Set Password'}
                </h2>
                <p class="mt-1 text-sm text-zinc-500 dark:text-zinc-400">
                    {#if has_password}
                        Ensure your account uses a strong password (minimum 8 characters). Updating your password logs out other devices.
                    {:else}
                        Your account currently signs in with a social provider. Set a password to also sign in with email or unlink your provider.
                    {/if}
                </p>
            </div>

            <Form
                action="/settings/password"
                method="put"
                resetOnSuccess
                resetOnError={['current_password', 'password', 'password_confirmation']}
                options={{ preserveScroll: true }}
                class="space-y-4"
            >
                {#snippet children({ errors, processing, recentlySuccessful })}
                    {#if has_password}
                        <div>
                            <label
                                for="current_password"
                                class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300"
                            >
                                Current password
                            </label>
                            <input
                                id="current_password"
                                name="current_password"
                                type="password"
                                required
                                autocomplete="current-password"
                                class="w-full rounded-lg border border-zinc-300 bg-white px-3.5 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                            />
                            {#if errors.current_password}
                                <p class="mt-1.5 text-xs text-rose-600 dark:text-rose-400">{errors.current_password}</p>
                            {/if}
                        </div>
                    {/if}

                    <div>
                        <label
                            for="new_password"
                            class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300"
                        >
                            New password
                        </label>
                        <input
                            id="new_password"
                            name="password"
                            type="password"
                            required
                            autocomplete="new-password"
                            class="w-full rounded-lg border border-zinc-300 bg-white px-3.5 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                        />
                        {#if errors.password}
                            <p class="mt-1.5 text-xs text-rose-600 dark:text-rose-400">{errors.password}</p>
                        {/if}
                    </div>

                    <div>
                        <label
                            for="password_confirmation"
                            class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300"
                        >
                            Confirm new password
                        </label>
                        <input
                            id="password_confirmation"
                            name="password_confirmation"
                            type="password"
                            required
                            autocomplete="new-password"
                            class="w-full rounded-lg border border-zinc-300 bg-white px-3.5 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                        />
                        {#if errors.password_confirmation}
                            <p class="mt-1.5 text-xs text-rose-600 dark:text-rose-400">{errors.password_confirmation}</p>
                        {/if}
                    </div>

                    <div class="flex items-center gap-3 pt-1">
                        <button
                            type="submit"
                            disabled={processing}
                            class="rounded-lg bg-zinc-900 px-4 py-2 text-sm font-medium text-white transition hover:bg-zinc-800 disabled:opacity-60 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-white"
                        >
                            {processing ? 'Saving...' : has_password ? 'Update password' : 'Set password'}
                        </button>
                        {#if recentlySuccessful}
                            <span class="text-xs font-medium text-emerald-600 dark:text-emerald-400">
                                Password updated.
                            </span>
                        {/if}
                    </div>
                {/snippet}
            </Form>
        </section>

        <!-- Connected Accounts Card -->
        <section class="rounded-2xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#141413]">
            <div class="mb-4">
                <h2 class="text-base font-semibold tracking-tight">Connected Accounts</h2>
                <p class="mt-1 text-sm text-zinc-500 dark:text-zinc-400">
                    Link GitHub or Google for fast single sign-on access to your Largo workspace.
                </p>
            </div>

            {#if user?.provider}
                <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-emerald-200/80 bg-emerald-50/50 px-4 py-3 dark:border-emerald-900/50 dark:bg-emerald-950/25">
                    <div class="flex items-center gap-2.5">
                        <span class="rounded-full bg-emerald-600 px-2 py-0.5 text-[10px] font-semibold uppercase text-white">
                            Connected
                        </span>
                        <span class="text-sm font-medium capitalize text-zinc-900 dark:text-zinc-100">
                            {user.provider}
                        </span>
                    </div>
                    <button
                        type="button"
                        disabled={!has_password || unlinkingSocial}
                        onclick={unlinkSocial}
                        title={!has_password ? 'Set a password first to disconnect your social account' : 'Disconnect provider'}
                        class="rounded-lg border border-rose-200 bg-white px-3 py-1.5 text-xs font-medium text-rose-700 transition hover:bg-rose-50 disabled:cursor-not-allowed disabled:opacity-50 dark:border-rose-900/60 dark:bg-zinc-900 dark:text-rose-300"
                    >
                        {unlinkingSocial ? 'Disconnecting...' : 'Disconnect'}
                    </button>
                </div>
            {:else}
                <div class="flex flex-wrap gap-3">
                    <a
                        href="/auth/github/redirect"
                        class="inline-flex items-center gap-2 rounded-xl border border-zinc-300 bg-white px-4 py-2 text-xs font-medium text-zinc-800 transition hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100 dark:hover:bg-zinc-800"
                    >
                        Connect GitHub
                    </a>
                    <a
                        href="/auth/google/redirect"
                        class="inline-flex items-center gap-2 rounded-xl border border-zinc-300 bg-white px-4 py-2 text-xs font-medium text-zinc-800 transition hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100 dark:hover:bg-zinc-800"
                    >
                        Connect Google
                    </a>
                </div>
            {/if}
        </section>

        <!-- Active Browser Sessions Card -->
        <section class="rounded-2xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#141413]">
            <div class="mb-4 flex flex-wrap items-start justify-between gap-3">
                <div>
                    <h2 class="text-base font-semibold tracking-tight">Active Browser Sessions</h2>
                    <p class="mt-1 text-sm text-zinc-500 dark:text-zinc-400">
                        Manage and revoke active sessions across your browsers and devices.
                    </p>
                </div>
                {#if sessions.some((s) => !s.is_current)}
                    <button
                        type="button"
                        disabled={loggingOutOthers}
                        onclick={logoutOtherSessions}
                        class="rounded-lg border border-zinc-300 bg-white px-3 py-1.5 text-xs font-medium text-zinc-700 transition hover:bg-zinc-50 disabled:opacity-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800"
                    >
                        {loggingOutOthers ? 'Logging out...' : 'Log out other sessions'}
                    </button>
                {/if}
            </div>

            {#if sessions.length === 0}
                <p class="rounded-xl border border-dashed border-zinc-200 py-6 text-center text-xs text-zinc-500 dark:border-zinc-800">
                    No database-backed sessions found for this account.
                </p>
            {:else}
                <div class="space-y-2">
                    {#each sessions as s (s.id)}
                        <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-zinc-200/80 px-4 py-3 dark:border-zinc-800">
                            <div class="min-w-0">
                                <div class="flex flex-wrap items-center gap-2">
                                    <p class="text-sm font-medium text-zinc-900 dark:text-zinc-100">
                                        {describeUserAgent(s.user_agent)}
                                    </p>
                                    {#if s.is_current}
                                        <span class="rounded-full border border-emerald-200 bg-emerald-50 px-2 py-0.5 text-[10px] font-medium text-emerald-700 dark:border-emerald-900/60 dark:bg-emerald-950/50 dark:text-emerald-300">
                                            Current device
                                        </span>
                                    {/if}
                                </div>
                                <p class="mt-0.5 text-xs text-zinc-500 dark:text-zinc-400">
                                    IP: {s.ip_address || 'Unknown'} · Last active: {formatShortDate(s.last_activity)}
                                </p>
                            </div>
                            {#if !s.is_current}
                                <button
                                    type="button"
                                    disabled={revokingSessionId === s.id}
                                    onclick={() => revokeSession(s.id)}
                                    class="rounded-lg border border-rose-200 bg-rose-50 px-3 py-1.5 text-xs font-medium text-rose-700 transition hover:bg-rose-100 disabled:opacity-50 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300"
                                >
                                    Revoke
                                </button>
                            {/if}
                        </div>
                    {/each}
                </div>
            {/if}
        </section>

        <!-- Personal Access Tokens (REST API) -->
        <section class="rounded-2xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#141413]">
            <div class="mb-5 flex flex-wrap items-start justify-between gap-3">
                <div>
                    <h2 class="text-base font-semibold tracking-tight">Personal Access Tokens (REST API)</h2>
                    <p class="mt-1 text-sm text-zinc-500 dark:text-zinc-400">
                        Authenticate external scripts and CI pipelines against <code class="font-mono text-xs">/api/v1/*</code> using Bearer tokens.
                    </p>
                </div>
                <div class="flex flex-wrap items-center gap-2">
                    <span class="rounded-full border border-zinc-200 bg-zinc-50 px-2.5 py-1 font-mono text-[11px] font-medium text-zinc-600 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-300">
                        Authorization: Bearer lrg_...
                    </span>
                    <a
                        href="/api/docs"
                        target="_blank"
                        rel="noopener noreferrer"
                        class="rounded-full border border-indigo-200 bg-indigo-50 px-2.5 py-1 text-[11px] font-medium text-indigo-700 transition hover:bg-indigo-100 dark:border-indigo-500/30 dark:bg-indigo-500/15 dark:text-indigo-300"
                    >
                        Interactive API Docs (/api/docs) →
                    </a>
                </div>
            </div>

            {#if createdToken}
                <div class="mb-5 rounded-xl border border-emerald-200 bg-emerald-50/80 p-4 dark:border-emerald-900/60 dark:bg-emerald-950/35">
                    <div class="mb-2 flex items-center justify-between gap-3">
                        <p class="text-xs font-semibold text-emerald-900 dark:text-emerald-200">
                            New Personal Access Token (shown once)
                        </p>
                        <button
                            type="button"
                            onclick={() => copyPlainToken(createdToken)}
                            class="rounded-lg border border-emerald-300 bg-white px-2.5 py-1 text-xs font-medium text-emerald-800 transition hover:bg-emerald-50 dark:border-emerald-700 dark:bg-zinc-900 dark:text-emerald-300"
                        >
                            {copiedToken ? 'Copied!' : 'Copy token'}
                        </button>
                    </div>
                    <p class="break-all rounded-lg border border-emerald-200/80 bg-white px-3 py-2 font-mono text-xs text-zinc-900 dark:border-emerald-900/60 dark:bg-zinc-950 dark:text-emerald-200">
                        {createdToken}
                    </p>
                    <pre class="mt-2.5 overflow-x-auto rounded-lg bg-zinc-950 px-3 py-2 font-mono text-[11px] text-zinc-200">curl -H "Authorization: Bearer {createdToken}" http://127.0.0.1:8000/api/v1/projects</pre>
                </div>
            {/if}

            {#if !user?.email_verified_at}
                <div class="mb-5 rounded-xl border border-amber-200 bg-amber-50 p-4 text-xs text-amber-900 dark:border-amber-900/60 dark:bg-amber-950/40 dark:text-amber-200">
                    Verify your email address first before minting new Personal Access Tokens.
                    <Link href="/email/verify" class="ml-1 font-semibold underline">Open verification</Link>
                </div>
            {:else}
                <form
                    onsubmit={createToken}
                    class="mb-6 space-y-4 rounded-xl border border-zinc-200 bg-zinc-50/70 p-4 dark:border-zinc-800 dark:bg-zinc-900/40"
                >
                    <div class="grid gap-3 sm:grid-cols-3">
                        <div class="sm:col-span-2">
                            <label
                                for="token-name"
                                class="mb-1.5 block text-xs font-medium text-zinc-700 dark:text-zinc-300"
                            >
                                Token name
                            </label>
                            <input
                                id="token-name"
                                name="name"
                                type="text"
                                required
                                bind:value={tokenName}
                                placeholder="GitHub Actions Sync, CLI Script..."
                                class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                            />
                            {#if tokenErrors.name}
                                <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{tokenErrors.name}</p>
                            {/if}
                        </div>

                        <div>
                            <label
                                for="token-expiry"
                                class="mb-1.5 block text-xs font-medium text-zinc-700 dark:text-zinc-300"
                            >
                                Expiration
                            </label>
                            <select
                                id="token-expiry"
                                name="expires_in_days"
                                bind:value={expiresInDays}
                                class="w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-indigo-500 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                            >
                                <option value="7">7 days</option>
                                <option value="30">30 days</option>
                                <option value="90">90 days</option>
                                <option value="365">1 year</option>
                                <option value="0">Never expires</option>
                            </select>
                        </div>
                    </div>

                    <div>
                        <p class="mb-2 text-xs font-medium text-zinc-700 dark:text-zinc-300">Abilities (scopes)</p>
                        <div class="flex flex-wrap gap-2">
                            {#each available_abilities as ability (ability)}
                                {@const checked = selectedAbilities.includes(ability)}
                                <label
                                    class={`inline-flex cursor-pointer items-center gap-2 rounded-lg border px-3 py-1.5 text-xs font-medium transition ${
                                        checked
                                            ? 'border-indigo-500 bg-indigo-50 text-indigo-700 dark:border-indigo-400 dark:bg-indigo-950/40 dark:text-indigo-200'
                                            : 'border-zinc-200 bg-white text-zinc-600 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-400'
                                    }`}
                                >
                                    <input
                                        type="checkbox"
                                        value={ability}
                                        checked={checked}
                                        onchange={() => toggleAbility(ability)}
                                        class="h-3.5 w-3.5 rounded border-zinc-300 text-indigo-600"
                                    />
                                    <span class="font-mono">{ability}</span>
                                </label>
                            {/each}
                        </div>
                        {#if tokenErrors.abilities}
                            <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{tokenErrors.abilities}</p>
                        {/if}
                    </div>

                    <button
                        type="submit"
                        disabled={creatingToken}
                        class="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white shadow-2xs transition hover:bg-indigo-500 disabled:opacity-60"
                    >
                        {creatingToken ? 'Generating...' : 'Generate API token'}
                    </button>
                </form>
            {/if}

            {#if tokens.length === 0}
                <p class="rounded-xl border border-dashed border-zinc-200 py-6 text-center text-xs text-zinc-500 dark:border-zinc-800 dark:text-zinc-400">
                    No active Personal Access Tokens yet.
                </p>
            {:else}
                <div class="space-y-2">
                    {#each tokens as tok (tok.id)}
                        <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-zinc-200/80 px-4 py-3 dark:border-zinc-800">
                            <div class="min-w-0">
                                <div class="flex flex-wrap items-center gap-2">
                                    <p class="text-sm font-medium text-zinc-900 dark:text-zinc-100">{tok.name}</p>
                                    <code class="rounded bg-zinc-100 px-1.5 py-0.5 font-mono text-[11px] text-zinc-600 dark:bg-zinc-800 dark:text-zinc-300">
                                        {tok.token_prefix}...
                                    </code>
                                    {#each tok.abilities as scope (scope)}
                                        <span class="rounded-full border border-indigo-200 bg-indigo-50 px-2 py-0.5 font-mono text-[10px] font-medium text-indigo-700 dark:border-indigo-500/30 dark:bg-indigo-500/15 dark:text-indigo-300">
                                            {scope}
                                        </span>
                                    {/each}
                                </div>
                                <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                                    Last used: {formatShortDate(tok.last_used_at)} · Expires: {tok.expires_at ? formatShortDate(tok.expires_at) : 'Never'}
                                </p>
                            </div>
                            <button
                                type="button"
                                disabled={revokingId === tok.id}
                                onclick={() => revokeToken(tok)}
                                class="rounded-lg border border-rose-200 bg-rose-50 px-3 py-1.5 text-xs font-medium text-rose-700 transition hover:bg-rose-100 disabled:opacity-50 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300"
                            >
                                Revoke
                            </button>
                        </div>
                    {/each}
                </div>
            {/if}
        </section>

        <!-- Feature Flags Card -->
        {#if feature_catalog.length > 0}
            <section class="rounded-2xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#141413]">
                <div class="mb-5">
                    <h2 class="text-base font-semibold tracking-tight">Workspace Feature Flags</h2>
                    <p class="mt-1 text-sm text-zinc-500 dark:text-zinc-400">
                        Toggle optional workspace capabilities for your account. Changes take effect immediately.
                    </p>
                </div>

                <div class="divide-y divide-zinc-100 rounded-xl border border-zinc-200/80 dark:divide-zinc-800 dark:border-zinc-800">
                    {#each feature_catalog as flag (flag.name)}
                        {@const enabled = activeFeatures[flag.name] !== false}
                        <div class="flex items-center justify-between gap-4 px-4 py-3.5">
                            <div class="min-w-0">
                                <div class="flex items-center gap-2">
                                    <p class="text-sm font-medium text-zinc-900 dark:text-zinc-100">
                                        {flag.label}
                                    </p>
                                    <code class="rounded bg-zinc-100 px-1.5 py-0.5 font-mono text-[10px] text-zinc-500 dark:bg-zinc-800 dark:text-zinc-400">
                                        {flag.name}
                                    </code>
                                </div>
                                <p class="mt-0.5 text-xs text-zinc-500 dark:text-zinc-400">
                                    {flag.description}
                                </p>
                            </div>
                            <button
                                type="button"
                                role="switch"
                                aria-checked={enabled}
                                aria-label={`Toggle ${flag.label}`}
                                disabled={togglingFeature === flag.name}
                                onclick={() => toggleFeature(flag.name, enabled)}
                                class={`relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors focus:ring-2 focus:ring-indigo-500/40 focus:outline-none disabled:opacity-50 ${
                                    enabled ? 'bg-indigo-600' : 'bg-zinc-300 dark:bg-zinc-700'
                                }`}
                            >
                                <span
                                    class={`pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow transition ${
                                        enabled ? 'translate-x-5' : 'translate-x-0'
                                    }`}
                                ></span>
                            </button>
                        </div>
                    {/each}
                </div>
            </section>
        {/if}
    </div>
</AppLayout>
