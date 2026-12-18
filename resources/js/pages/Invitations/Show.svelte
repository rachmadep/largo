<script lang="ts">
    import { Form, Link, usePage } from '@inertiajs/svelte';
    import AuthLayout from '@/layouts/AuthLayout.svelte';
    import { getProjectColorStyle } from '@/lib/projectColors';
    import type { ProjectColor, SharedProps } from '@/types';

    interface InvitationSummary {
        token: string;
        email: string;
        role: string;
        expires_at: string;
        project_id: number;
        project_name: string;
        project_color: ProjectColor;
        inviter_name: string;
        valid: boolean;
        expired: boolean;
        accepted: boolean;
    }

    interface Props {
        invitation: InvitationSummary;
    }

    let { invitation }: Props = $props();
    const page = usePage<SharedProps>();
    const user = $derived(page.props.auth?.user ?? null);
    const projectStyle = $derived(getProjectColorStyle(invitation.project_color || 'indigo'));
</script>

<AuthLayout
    title="Project invitation"
    subtitle={invitation.valid
        ? `${invitation.inviter_name} invited you to collaborate in Largo.`
        : 'Review invitation status'}
    headline="Collaborate on live Kanban boards in real time."
>
    {#if invitation.valid}
        <div class="space-y-5 rounded-2xl border border-zinc-200 bg-zinc-50/70 p-5 dark:border-zinc-800 dark:bg-zinc-900/50">
            <div class="flex items-start justify-between gap-3">
                <div>
                    <div class="flex items-center gap-2">
                        <span class={`h-2.5 w-2.5 rounded-full ${projectStyle.dot}`}></span>
                        <h2 class="text-base font-semibold text-zinc-900 dark:text-zinc-100">
                            {invitation.project_name}
                        </h2>
                    </div>
                    <p class="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                        Invited as <span class="font-medium capitalize text-zinc-700 dark:text-zinc-200">{invitation.role}</span>
                        · For {invitation.email}
                    </p>
                </div>
                <span class="rounded-full border border-indigo-200 bg-indigo-50 px-2.5 py-0.5 text-[11px] font-medium text-indigo-700 dark:border-indigo-500/30 dark:bg-indigo-500/15 dark:text-indigo-300">
                    Expires {invitation.expires_at}
                </span>
            </div>

            {#if user}
                <div class="rounded-xl border border-zinc-200/80 bg-white px-3.5 py-2.5 text-xs text-zinc-600 dark:border-zinc-800 dark:bg-zinc-950/50 dark:text-zinc-300">
                    Signed in as <strong class="text-zinc-900 dark:text-white">{user.name}</strong> ({user.email})
                </div>

                <Form action={`/invitations/${invitation.token}/accept`} method="post">
                    {#snippet children({ processing })}
                        <button
                            type="submit"
                            disabled={processing}
                            class="w-full rounded-xl bg-indigo-600 px-4 py-2.5 text-sm font-medium text-white shadow-sm transition hover:bg-indigo-500 disabled:opacity-60 dark:bg-indigo-500 dark:hover:bg-indigo-400"
                        >
                            {processing ? 'Joining project...' : `Accept & Open ${invitation.project_name}`}
                        </button>
                    {/snippet}
                </Form>
            {:else}
                <p class="text-xs leading-relaxed text-zinc-600 dark:text-zinc-400">
                    Sign in or create an account with <strong class="text-zinc-800 dark:text-zinc-200">{invitation.email}</strong> to join automatically.
                </p>
                <div class="grid gap-2 sm:grid-cols-2">
                    <Link
                        href="/register"
                        class="inline-flex items-center justify-center rounded-xl bg-indigo-600 px-4 py-2.5 text-sm font-medium text-white shadow-sm transition hover:bg-indigo-500"
                    >
                        Create account
                    </Link>
                    <Link
                        href="/login"
                        class="inline-flex items-center justify-center rounded-xl border border-zinc-300 bg-white px-4 py-2.5 text-sm font-medium text-zinc-700 transition hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800"
                    >
                        Sign in
                    </Link>
                </div>
            {/if}
        </div>
    {:else}
        <div class="rounded-2xl border border-amber-200 bg-amber-50 p-5 text-sm text-amber-900 dark:border-amber-900/60 dark:bg-amber-950/40 dark:text-amber-200">
            <p class="font-medium">
                {#if invitation.accepted}
                    This invitation has already been accepted.
                {:else if invitation.expired}
                    This invitation link has expired.
                {:else}
                    This invitation link could not be found or was revoked.
                {/if}
            </p>
            <p class="mt-1 text-xs opacity-90">Ask the project owner to send you a fresh invite link.</p>
            <Link
                href={user ? '/dashboard' : '/login'}
                class="mt-3 inline-flex items-center rounded-lg bg-amber-700 px-3 py-1.5 text-xs font-medium text-white transition hover:bg-amber-600"
            >
                {user ? 'Go to dashboard' : 'Go to sign in'}
            </Link>
        </div>
    {/if}
</AuthLayout>
