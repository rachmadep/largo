<script lang="ts">
    import { Form, Link } from '@inertiajs/svelte';
    import AuthLayout from '@/layouts/AuthLayout.svelte';

    let showPassword = $state(false);
    let showConfirmPassword = $state(false);
</script>

<AuthLayout
    title="Create your Largo account"
    subtitle="Set up your workspace in seconds and move work forward."
    headline="Build rhythm across every project."
>
    <Form action="/register" method="post" resetOnError={['password', 'password_confirmation']} class="space-y-4">
        {#snippet children({ errors, processing })}
            <div>
                <label for="name" class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300">
                    Full name
                </label>
                <input
                    id="name"
                    name="name"
                    type="text"
                    required
                    autocomplete="name"
                    enterkeyhint="next"
                    placeholder="Alex Rivera"
                    class="w-full rounded-xl border border-zinc-300 bg-white px-3.5 py-2.5 text-sm text-zinc-900 shadow-2xs transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100 dark:focus:border-indigo-400 dark:focus:ring-indigo-400/20"
                />
                {#if errors.name}
                    <p class="mt-1.5 text-xs text-rose-600 dark:text-rose-400">{errors.name}</p>
                {/if}
            </div>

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
                    placeholder="you@example.com"
                    class="w-full rounded-xl border border-zinc-300 bg-white px-3.5 py-2.5 text-sm text-zinc-900 shadow-2xs transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100 dark:focus:border-indigo-400 dark:focus:ring-indigo-400/20"
                />
                {#if errors.email}
                    <p class="mt-1.5 text-xs text-rose-600 dark:text-rose-400">{errors.email}</p>
                {/if}
            </div>

            <div>
                <label for="password" class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300">
                    Password
                </label>
                <div class="relative">
                    <input
                        id="password"
                        name="password"
                        type={showPassword ? 'text' : 'password'}
                        required
                        autocomplete="new-password"
                        enterkeyhint="next"
                        placeholder="At least 8 characters"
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

            <div>
                <label
                    for="password_confirmation"
                    class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300"
                >
                    Confirm password
                </label>
                <div class="relative">
                    <input
                        id="password_confirmation"
                        name="password_confirmation"
                        type={showConfirmPassword ? 'text' : 'password'}
                        required
                        autocomplete="new-password"
                        enterkeyhint="done"
                        placeholder="Repeat password"
                        class="w-full rounded-xl border border-zinc-300 bg-white py-2.5 pr-16 pl-3.5 text-sm text-zinc-900 shadow-2xs transition focus:border-indigo-500 focus:ring-4 focus:ring-indigo-500/15 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100 dark:focus:border-indigo-400 dark:focus:ring-indigo-400/20"
                    />
                    <button
                        type="button"
                        onclick={() => (showConfirmPassword = !showConfirmPassword)}
                        aria-pressed={showConfirmPassword}
                        aria-label={showConfirmPassword ? 'Hide confirmation password' : 'Show confirmation password'}
                        class="absolute inset-y-1.5 right-1.5 rounded-lg px-2.5 text-xs font-medium text-zinc-500 transition hover:bg-zinc-100 hover:text-zinc-800 dark:text-zinc-400 dark:hover:bg-zinc-800 dark:hover:text-zinc-200"
                    >
                        {showConfirmPassword ? 'Hide' : 'Show'}
                    </button>
                </div>
                {#if errors.password_confirmation}
                    <p class="mt-1.5 text-xs text-rose-600 dark:text-rose-400">{errors.password_confirmation}</p>
                {/if}
            </div>

            <button
                type="submit"
                disabled={processing}
                class="w-full rounded-xl bg-indigo-600 px-4 py-2.5 text-sm font-medium text-white shadow-sm transition hover:bg-indigo-500 focus:ring-4 focus:ring-indigo-500/25 focus:outline-none disabled:cursor-not-allowed disabled:opacity-60 dark:bg-indigo-500 dark:hover:bg-indigo-400"
            >
                {processing ? 'Creating account...' : 'Create account'}
            </button>
        {/snippet}
    </Form>

    <div class="my-5 flex items-center gap-3">
        <div class="h-px flex-1 bg-zinc-200 dark:bg-zinc-800"></div>
        <span class="text-xs font-medium text-zinc-400 dark:text-zinc-500">or sign up with</span>
        <div class="h-px flex-1 bg-zinc-200 dark:bg-zinc-800"></div>
    </div>

    <div class="grid grid-cols-2 gap-3">
        <a
            href="/auth/github/redirect"
            class="inline-flex items-center justify-center gap-2 rounded-xl border border-zinc-300 bg-white px-3.5 py-2.5 text-sm font-medium text-zinc-800 shadow-2xs transition hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100 dark:hover:bg-zinc-800"
        >
            <svg class="h-4 w-4" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
                <path
                    fill-rule="evenodd"
                    clip-rule="evenodd"
                    d="M12 2C6.477 2 2 6.484 2 12.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.53 1.032 1.53 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0 1 12 6.844a9.59 9.59 0 0 1 2.504.337c1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.202 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.943.359.309.678.92.678 1.855 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.02 10.02 0 0 0 22 12.017C22 6.484 17.522 2 12 2Z"
                />
            </svg>
            GitHub
        </a>
        <a
            href="/auth/google/redirect"
            class="inline-flex items-center justify-center gap-2 rounded-xl border border-zinc-300 bg-white px-3.5 py-2.5 text-sm font-medium text-zinc-800 shadow-2xs transition hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100 dark:hover:bg-zinc-800"
        >
            <svg class="h-4 w-4" viewBox="0 0 24 24" aria-hidden="true">
                <path fill="#4285F4" d="M23.52 12.27c0-.85-.08-1.68-.22-2.48H12v4.69h6.46a5.52 5.52 0 0 1-2.39 3.62v3.01h3.87c2.26-2.08 3.58-5.15 3.58-8.84Z" />
                <path fill="#34A853" d="M12 24c3.24 0 5.95-1.07 7.94-2.89l-3.87-3.01c-1.07.72-2.45 1.15-4.07 1.15-3.13 0-5.78-2.11-6.73-4.96H1.27v3.1A12 12 0 0 0 12 24Z" />
                <path fill="#FBBC05" d="M5.27 14.29A7.19 7.19 0 0 1 4.9 12c0-.8.14-1.57.37-2.29v-3.1H1.27A12 12 0 0 0 0 12c0 1.94.46 3.77 1.27 5.39l4-3.1Z" />
                <path fill="#EA4335" d="M12 4.75c1.76 0 3.34.61 4.58 1.8l3.44-3.44C17.95 1.19 15.24 0 12 0A12 12 0 0 0 1.27 6.61l4 3.1C6.22 6.86 8.87 4.75 12 4.75Z" />
            </svg>
            Google
        </a>
    </div>

    <p class="mt-6 text-center text-sm text-zinc-600 dark:text-zinc-400">
        Already have an account?
        <Link
            href="/login"
            class="ml-1 font-medium text-indigo-600 underline underline-offset-4 hover:text-indigo-500 dark:text-indigo-400 dark:hover:text-indigo-300"
        >
            Sign in
        </Link>
    </p>
</AuthLayout>
