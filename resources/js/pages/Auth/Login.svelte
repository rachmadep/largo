<script lang="ts">
    import { Form, Link } from '@inertiajs/svelte';
    import AuthLayout from '@/layouts/AuthLayout.svelte';
</script>

<AuthLayout title="Sign in to your workspace" subtitle="Enter your credentials to access your dashboard">
    <Form action="/login" method="post" resetOnError={['password']} class="space-y-4">
        {#snippet children({ errors, processing })}
            <div>
                <label for="email" class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300">
                    Email address
                </label>
                <input
                    id="email"
                    name="email"
                    type="email"
                    required
                    autocomplete="email"
                    placeholder="you@example.com"
                    class="w-full rounded-lg border border-zinc-300 bg-white px-3.5 py-2 text-sm text-zinc-900 shadow-2xs transition focus:border-zinc-900 focus:ring-2 focus:ring-zinc-900/10 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100 dark:focus:border-zinc-400 dark:focus:ring-zinc-400/20"
                />
                {#if errors.email}
                    <p class="mt-1.5 text-xs text-rose-600 dark:text-rose-400">{errors.email}</p>
                {/if}
            </div>

            <div>
                <label for="password" class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300">
                    Password
                </label>
                <input
                    id="password"
                    name="password"
                    type="password"
                    required
                    autocomplete="current-password"
                    placeholder="••••••••"
                    class="w-full rounded-lg border border-zinc-300 bg-white px-3.5 py-2 text-sm text-zinc-900 shadow-2xs transition focus:border-zinc-900 focus:ring-2 focus:ring-zinc-900/10 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100 dark:focus:border-zinc-400 dark:focus:ring-zinc-400/20"
                />
                {#if errors.password}
                    <p class="mt-1.5 text-xs text-rose-600 dark:text-rose-400">{errors.password}</p>
                {/if}
            </div>

            <div class="flex items-center justify-between pt-1">
                <label class="flex cursor-pointer items-center gap-2 text-sm text-zinc-600 dark:text-zinc-400">
                    <input
                        type="checkbox"
                        name="remember"
                        value="1"
                        class="h-4 w-4 rounded border-zinc-300 text-zinc-900 focus:ring-zinc-900 dark:border-zinc-700 dark:bg-zinc-900"
                    />
                    <span>Remember me</span>
                </label>
            </div>

            <button
                type="submit"
                disabled={processing}
                class="w-full rounded-lg bg-zinc-900 px-4 py-2.5 text-sm font-medium text-white shadow-xs transition hover:bg-zinc-800 disabled:cursor-not-allowed disabled:opacity-60 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-white"
            >
                {processing ? 'Signing in...' : 'Sign in'}
            </button>
        {/snippet}
    </Form>

    <div class="mt-6 rounded-xl border border-zinc-200 bg-zinc-50 p-3.5 text-xs text-zinc-600 dark:border-zinc-800 dark:bg-zinc-900/60 dark:text-zinc-400">
        <p class="font-medium text-zinc-800 dark:text-zinc-200">Demo account (from database seeder)</p>
        <p class="mt-1 font-mono">demo@example.com / password</p>
    </div>

    <p class="mt-6 text-center text-sm text-zinc-600 dark:text-zinc-400">
        Don&apos;t have an account?
        <Link
            href="/register"
            class="ml-1 font-medium text-zinc-900 underline underline-offset-4 hover:text-zinc-700 dark:text-zinc-100 dark:hover:text-zinc-300"
        >
            Create one
        </Link>
    </p>
</AuthLayout>
