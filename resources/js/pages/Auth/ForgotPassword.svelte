<script lang="ts">
    import { Form, Link, usePage } from '@inertiajs/svelte';
    import AuthLayout from '@/layouts/AuthLayout.svelte';
    import type { SharedProps } from '@/types';

    const page = usePage<SharedProps>();
    const status = $derived(
        typeof page.flash?.status === 'string'
            ? page.flash.status
            : typeof page.props.status === 'string'
              ? page.props.status
              : null,
    );
</script>

<AuthLayout
    title="Reset your password"
    subtitle="Enter your email address and we'll send you a single-use password reset link."
    headline="Get back into your workspace securely."
>
    {#if status}
        <div
            role="status"
            class="mb-5 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800 dark:border-emerald-900/60 dark:bg-emerald-950/40 dark:text-emerald-200"
        >
            {status}
        </div>
    {/if}

    <Form action="/forgot-password" method="post" class="space-y-4">
        {#snippet children({ errors, processing })}
            <div>
                <label for="forgot-email" class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300">
                    Email address
                </label>
                <input
                    id="forgot-email"
                    name="email"
                    type="email"
                    required
                    autocomplete="email"
                    spellcheck={false}
                    placeholder="you@example.com"
                    class="w-full rounded-xl border border-zinc-300 bg-white px-3.5 py-2.5 text-sm text-zinc-900 shadow-2xs transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100 dark:focus:border-indigo-400 dark:focus:ring-indigo-400/20"
                />
                {#if errors.email}
                    <p class="mt-1.5 text-xs text-rose-600 dark:text-rose-400">{errors.email}</p>
                {/if}
            </div>

            <button
                type="submit"
                disabled={processing}
                class="w-full rounded-xl bg-indigo-600 px-4 py-2.5 text-sm font-medium text-white shadow-sm transition hover:bg-indigo-500 focus:ring-4 focus:ring-indigo-500/25 focus:outline-none disabled:cursor-not-allowed disabled:opacity-60 dark:bg-indigo-500 dark:hover:bg-indigo-400"
            >
                {processing ? 'Sending link...' : 'Email password reset link'}
            </button>
        {/snippet}
    </Form>

    <p class="mt-6 text-center text-sm text-zinc-600 dark:text-zinc-400">
        Remembered your password?
        <Link
            href="/login"
            class="ml-1 font-medium text-indigo-600 underline underline-offset-4 hover:text-indigo-500 dark:text-indigo-400 dark:hover:text-indigo-300"
        >
            Back to sign in
        </Link>
    </p>
</AuthLayout>
