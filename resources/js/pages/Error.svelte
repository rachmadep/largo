<script lang="ts">
    import { Link } from '@inertiajs/svelte';
    import LargoLogo from '@/components/LargoLogo.svelte';

    interface Props {
        error: {
            status: number;
            message: string;
        };
    }

    let { error }: Props = $props();
</script>

<svelte:head>
    <title>{error.status} — Largo</title>
</svelte:head>

<div class="flex min-h-screen flex-col items-center justify-center bg-white px-6 text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
    <div class="mb-6">
        <LargoLogo size="sm" />
    </div>

    <main class="flex items-center gap-4 text-[#706f6c] dark:text-[#A1A09A]">
        <span class="border-r border-[#1b1b18]/10 pr-4 text-lg font-medium text-[#1b1b18] dark:border-white/15 dark:text-[#EDEDEC]">
            {error.status}
        </span>
        <p class="text-sm">{error.message}</p>
    </main>

    <Link
        href="/"
        class="mt-6 text-xs font-medium text-indigo-600 underline underline-offset-4 hover:text-indigo-500 dark:text-indigo-400 dark:hover:text-indigo-300"
    >
        Back to Largo
    </Link>
</div>
