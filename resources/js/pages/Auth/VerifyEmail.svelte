<script lang="ts">
    import { Form, Link, usePage } from '@inertiajs/svelte';
    import AuthLayout from '@/layouts/AuthLayout.svelte';
    import type { SharedProps } from '@/types';

    interface Props {
        email: string;
    }

    let { email }: Props = $props();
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
    title="Verify your email address"
    subtitle={`Confirm ${email} to unlock REST API Personal Access Tokens and secure workspace notifications.`}
    headline="One click to confirm your workspace identity."
>
    {#if status}
        <div
            role="status"
            class="mb-5 rounded-xl border border-indigo-200 bg-indigo-50 px-4 py-3 text-sm text-indigo-800 dark:border-indigo-900/60 dark:bg-indigo-950/40 dark:text-indigo-200"
        >
            {status}
        </div>
    {/if}

    <div class="space-y-4 rounded-2xl border border-zinc-200 bg-zinc-50/70 p-5 dark:border-zinc-800 dark:bg-zinc-900/50">
        <p class="text-sm text-zinc-600 dark:text-zinc-300">
            We sent a signed verification link to <strong class="font-medium text-zinc-900 dark:text-white">{email}</strong>.
            Didn&apos;t receive the email? Send another verification link anytime.
        </p>

        <Form action="/email/verification-notification" method="post">
            {#snippet children({ processing })}
                <button
                    type="submit"
                    disabled={processing}
                    class="w-full rounded-xl bg-indigo-600 px-4 py-2.5 text-sm font-medium text-white shadow-sm transition hover:bg-indigo-500 disabled:opacity-60 dark:bg-indigo-500 dark:hover:bg-indigo-400"
                >
                    {processing ? 'Sending...' : 'Resend verification email'}
                </button>
            {/snippet}
        </Form>
    </div>

    <div class="mt-6 flex items-center justify-between text-sm">
        <Link
            href="/dashboard"
            class="font-medium text-zinc-600 underline underline-offset-4 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-zinc-100"
        >
            Continue to dashboard
        </Link>
        <Form action="/logout" method="post">
            {#snippet children({ processing })}
                <button
                    type="submit"
                    disabled={processing}
                    class="font-medium text-zinc-500 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-zinc-100"
                >
                    Sign out
                </button>
            {/snippet}
        </Form>
    </div>
</AuthLayout>
