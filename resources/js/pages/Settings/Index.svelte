<script lang="ts">
    import { Form, usePage } from '@inertiajs/svelte';
    import AppLayout from '@/layouts/AppLayout.svelte';
    import type { SharedProps } from '@/types';

    const page = usePage<SharedProps>();
    const user = $derived(page.props.auth?.user ?? null);
</script>

<AppLayout title="Account Settings" description="Manage your profile information and password">
    <div class="grid max-w-3xl gap-6">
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
