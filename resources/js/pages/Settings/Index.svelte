<script lang="ts">
    import { Form, usePage } from '@inertiajs/svelte';
    import AppLayout from '@/layouts/AppLayout.svelte';
    import { setTheme, systemTheme, themePreference, type ThemePreference } from '@/lib/theme';
    import type { SharedProps } from '@/types';

    const page = usePage<SharedProps>();
    const user = $derived(page.props.auth?.user ?? null);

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
                        <label
                            for="profile-email"
                            class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300"
                        >
                            Email
                        </label>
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
                <h2 class="text-base font-semibold tracking-tight">Update Password</h2>
                <p class="mt-1 text-sm text-zinc-500 dark:text-zinc-400">
                    Ensure your account uses a strong password (minimum 8 characters). Updating your password logs out other devices.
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
                            {processing ? 'Updating...' : 'Update password'}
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
    </div>
</AppLayout>
