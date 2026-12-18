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
