<script lang="ts">
    import { Link, usePage } from '@inertiajs/svelte';
    import type { Snippet } from 'svelte';
    import LargoLogo from '@/components/LargoLogo.svelte';
    import type { SharedProps } from '@/types';

    interface Props {
        title: string;
        subtitle: string;
        children: Snippet;
    }

    let { title, subtitle, children }: Props = $props();
    const page = usePage<SharedProps>();
    const brandName = $derived(page.props.name || 'Largo');
</script>

<svelte:head>
    <title>{title} — {brandName}</title>
</svelte:head>

<div class="flex min-h-screen flex-col items-center justify-center bg-[#FDFDFC] px-4 py-10 text-zinc-900 dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
    <div class="w-full max-w-md">
        <div class="mb-8 flex flex-col items-center text-center">
            <Link
                href="/"
                class="mb-4 inline-flex items-center rounded-2xl border border-zinc-200 bg-white px-4 py-2 text-zinc-900 shadow-xs transition hover:border-indigo-300 dark:border-zinc-800 dark:bg-zinc-900 dark:text-zinc-100 dark:hover:border-indigo-500/40"
            >
                <LargoLogo size="md" name={brandName} showTagline={true} />
            </Link>
            <h1 class="text-2xl font-semibold tracking-tight">{title}</h1>
            <p class="mt-1.5 text-sm text-zinc-600 dark:text-zinc-400">{subtitle}</p>
        </div>

        <div class="rounded-2xl border border-zinc-200/90 bg-white p-6 shadow-sm sm:p-8 dark:border-zinc-800 dark:bg-[#141413]">
            {@render children()}
        </div>
    </div>
</div>
