<script lang="ts">
    interface Props {
        error: {
            status: number;
            message: string;
        };
    }

    let { error }: Props = $props();
</script>

<svelte:head>
    <title>{error.status} — {error.message}</title>
</svelte:head>

<div class="flex min-h-screen items-center justify-center bg-white px-6 text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
    <main class="flex items-center gap-4 text-[#706f6c] dark:text-[#A1A09A]">
        <span class="border-r border-[#1b1b18]/10 pr-4 text-lg font-medium text-[#1b1b18] dark:border-white/15 dark:text-[#EDEDEC]">
            {error.status}
        </span>
        <p class="text-sm">{error.message}</p>
    </main>
</div>
