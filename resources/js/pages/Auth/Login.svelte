<script lang="ts">
    import { Form, Link } from '@inertiajs/svelte';
    import AuthLayout from '@/layouts/AuthLayout.svelte';

    let email = $state('');
    let password = $state('');
    let showPassword = $state(false);

    function fillDemoCredentials() {
        email = 'demo@example.com';
        password = 'password';
    }
</script>

<AuthLayout
    title="Sign in to Largo"
    subtitle="Pick up right where you left off in your workspace."
    headline="Your tasks, projects, and live board in sync."
>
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
                    autocomplete="username"
                    spellcheck={false}
                    enterkeyhint="next"
                    bind:value={email}
                    placeholder="you@example.com"
                    class="w-full rounded-xl border border-zinc-300 bg-white px-3.5 py-2.5 text-sm text-zinc-900 shadow-2xs transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100 dark:focus:border-indigo-400 dark:focus:ring-indigo-400/20"
                />
                {#if errors.email}
                    <p class="mt-1.5 text-xs text-rose-600 dark:text-rose-400">{errors.email}</p>
                {/if}
            </div>

            <div>
                <div class="mb-1.5 flex items-center justify-between">
                    <label for="password" class="block text-sm font-medium text-zinc-700 dark:text-zinc-300">
                        Password
                    </label>
                    <Link
                        href="/forgot-password"
                        class="text-xs font-medium text-indigo-600 hover:text-indigo-500 dark:text-indigo-400 dark:hover:text-indigo-300"
                    >
                        Forgot password?
                    </Link>
                </div>
                <div class="relative">
                    <input
                        id="password"
                        name="password"
                        type={showPassword ? 'text' : 'password'}
                        required
                        autocomplete="current-password"
                        enterkeyhint="done"
                        bind:value={password}
                        placeholder="••••••••"
                        class="w-full rounded-xl border border-zinc-300 bg-white py-2.5 pr-16 pl-3.5 text-sm text-zinc-900 shadow-2xs transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100 dark:focus:border-indigo-400 dark:focus:ring-indigo-400/20"
                    />
                    <button
                        type="button"
                        onclick={() => (showPassword = !showPassword)}
                        aria-pressed={showPassword}
                        aria-label={showPassword ? 'Hide password' : 'Show password'}
                        class="absolute inset-y-1.5 right-1.5 rounded-lg px-2.5 text-xs font-medium text-zinc-500 transition hover:bg-zinc-100 hover:text-zinc-800 dark:text-zinc-400 dark:hover:bg-zinc-800 dark:hover:text-zinc-200"
                    >
                        {showPassword ? 'Hide' : 'Show'}
                    </button>
                </div>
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
                        class="h-4 w-4 rounded border-zinc-300 text-indigo-600 focus:ring-indigo-500 dark:border-zinc-700 dark:bg-zinc-900"
                    />
                    <span>Remember me</span>
                </label>
            </div>

            <button
                type="submit"
                disabled={processing}
                class="w-full rounded-xl bg-indigo-600 px-4 py-2.5 text-sm font-medium text-white shadow-sm transition hover:bg-indigo-500 focus:ring-4 focus:ring-indigo-500/25 focus:outline-none disabled:cursor-not-allowed disabled:opacity-60 dark:bg-indigo-500 dark:hover:bg-indigo-400"
            >
                {processing ? 'Signing in...' : 'Sign in'}
            </button>
        {/snippet}
    </Form>

    <div class="mt-6 flex items-center justify-between gap-3 rounded-xl border border-indigo-200/70 bg-indigo-50/70 p-3.5 text-xs dark:border-indigo-500/20 dark:bg-indigo-950/30">
        <div class="min-w-0">
            <p class="font-medium text-zinc-800 dark:text-zinc-200">Demo account (seeded)</p>
            <p class="mt-0.5 truncate font-mono text-zinc-600 dark:text-zinc-400">demo@example.com / password</p>
        </div>
        <button
            type="button"
            onclick={fillDemoCredentials}
            class="shrink-0 rounded-lg border border-indigo-200 bg-white px-2.5 py-1.5 text-xs font-medium text-indigo-700 shadow-2xs transition hover:bg-indigo-50 dark:border-indigo-500/30 dark:bg-zinc-900 dark:text-indigo-300 dark:hover:bg-indigo-950/60"
        >
            Fill demo
        </button>
    </div>

    <p class="mt-6 text-center text-sm text-zinc-600 dark:text-zinc-400">
        Don&apos;t have an account?
        <Link
            href="/register"
            class="ml-1 font-medium text-indigo-600 underline underline-offset-4 hover:text-indigo-500 dark:text-indigo-400 dark:hover:text-indigo-300"
        >
            Create one
        </Link>
    </p>
</AuthLayout>
