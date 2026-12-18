<script lang="ts">
    import { Form, Link } from '@inertiajs/svelte';
    import AuthLayout from '@/layouts/AuthLayout.svelte';

    interface Props {
        token: string;
        email: string;
        valid: boolean;
    }

    let { token, email, valid }: Props = $props();
</script>

<AuthLayout
    title="Choose a new password"
    subtitle="Set a strong password (minimum 8 characters) to regain access to your workspace."
    headline="Fresh credentials, seamless sync."
>
    {#if !valid}
        <div class="rounded-xl border border-rose-200 bg-rose-50 p-4 text-sm text-rose-800 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-200">
            <p class="font-medium">This password reset link is invalid or has expired.</p>
            <p class="mt-1 text-xs opacity-90">
                Reset links remain valid for 60 minutes and can only be used once.
            </p>
            <Link
                href="/forgot-password"
                class="mt-3 inline-flex items-center rounded-lg bg-rose-600 px-3 py-1.5 text-xs font-medium text-white transition hover:bg-rose-500"
            >
                Request a new reset link
            </Link>
        </div>
    {:else}
        <Form
            action="/reset-password"
            method="post"
            resetOnError={['password', 'password_confirmation']}
            class="space-y-4"
        >
            {#snippet children({ errors, processing })}
                <input type="hidden" name="token" value={token} />

                <div>
                    <label for="reset-email" class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300">
                        Email address
                    </label>
                    <input
                        id="reset-email"
                        name="email"
                        type="email"
                        readonly
                        autocomplete="username"
                        value={email}
                        class="w-full rounded-xl border border-zinc-200 bg-zinc-50 px-3.5 py-2.5 text-sm text-zinc-700 dark:border-zinc-800 dark:bg-zinc-900/60 dark:text-zinc-300"
                    />
                    {#if errors.email}
                        <p class="mt-1.5 text-xs text-rose-600 dark:text-rose-400">{errors.email}</p>
                    {/if}
                </div>

                <div>
                    <label for="reset-password" class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300">
                        New password
                    </label>
                    <input
                        id="reset-password"
                        name="password"
                        type="password"
                        required
                        autocomplete="new-password"
                        placeholder="At least 8 characters"
                        class="w-full rounded-xl border border-zinc-300 bg-white px-3.5 py-2.5 text-sm text-zinc-900 shadow-2xs transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                    />
                    {#if errors.password}
                        <p class="mt-1.5 text-xs text-rose-600 dark:text-rose-400">{errors.password}</p>
                    {/if}
                </div>

                <div>
                    <label
                        for="reset-password-confirmation"
                        class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300"
                    >
                        Confirm new password
                    </label>
                    <input
                        id="reset-password-confirmation"
                        name="password_confirmation"
                        type="password"
                        required
                        autocomplete="new-password"
                        placeholder="Repeat new password"
                        class="w-full rounded-xl border border-zinc-300 bg-white px-3.5 py-2.5 text-sm text-zinc-900 shadow-2xs transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                    />
                </div>

                <button
                    type="submit"
                    disabled={processing}
                    class="w-full rounded-xl bg-indigo-600 px-4 py-2.5 text-sm font-medium text-white shadow-sm transition hover:bg-indigo-500 focus:ring-4 focus:ring-indigo-500/25 focus:outline-none disabled:cursor-not-allowed disabled:opacity-60 dark:bg-indigo-500 dark:hover:bg-indigo-400"
                >
                    {processing ? 'Updating password...' : 'Reset password'}
                </button>
            {/snippet}
        </Form>
    {/if}
</AuthLayout>
