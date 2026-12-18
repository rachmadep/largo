<script lang="ts">
    interface Props {
        size?: 'sm' | 'md' | 'lg';
        showWordmark?: boolean;
        showTagline?: boolean;
        inverted?: boolean;
        name?: string;
        tagline?: string;
    }

    let {
        size = 'md',
        showWordmark = true,
        showTagline = false,
        inverted = false,
        name = 'Largo',
        tagline = 'Calm momentum for real-time work.',
    }: Props = $props();

    const uid = $props.id();

    const iconClass = $derived(
        size === 'sm' ? 'h-7 w-7' : size === 'lg' ? 'h-11 w-11' : 'h-9 w-9',
    );
    const wordmarkClass = $derived(
        size === 'sm' ? 'text-sm' : size === 'lg' ? 'text-xl' : 'text-base',
    );
</script>

<span class="inline-flex items-center gap-2.5">
    <svg
        viewBox="0 0 32 32"
        fill="none"
        aria-hidden="true"
        class={`${iconClass} shrink-0 drop-shadow-xs`}
    >
        <defs>
            <linearGradient
                id={`largo-bg-${uid}`}
                x1="2"
                y1="2"
                x2="30"
                y2="30"
                gradientUnits="userSpaceOnUse"
            >
                <stop offset="0%" stop-color="#1E1B4B" />
                <stop offset="55%" stop-color="#4338CA" />
                <stop offset="100%" stop-color="#6366F1" />
            </linearGradient>
        </defs>
        <rect x="1" y="1" width="30" height="30" rx="8" fill={`url(#largo-bg-${uid})`} />
        <rect x="1.5" y="1.5" width="29" height="29" rx="7.5" stroke="rgba(255,255,255,0.16)" />
        <rect x="8" y="7" width="4.5" height="18" rx="2.25" fill="#FFFFFF" />
        <rect x="8" y="20.5" width="16" height="4.5" rx="2.25" fill="#FFFFFF" />
        <rect x="15" y="7.5" width="9" height="4" rx="2" fill="#38BDF8" />
        <rect x="15" y="14" width="6.2" height="4" rx="2" fill="#C7D2FE" />
    </svg>

    {#if showWordmark}
        <span class="flex min-w-0 flex-col text-left">
            <span
                class={`truncate font-semibold tracking-tight leading-tight ${wordmarkClass} ${
                    inverted ? 'text-white' : 'text-zinc-900 dark:text-zinc-100'
                }`}
            >
                {name}
            </span>
            {#if showTagline}
                <span
                    class={`truncate text-[11px] font-normal ${
                        inverted ? 'text-indigo-200/80' : 'text-zinc-500 dark:text-zinc-400'
                    }`}
                >
                    {tagline}
                </span>
            {/if}
        </span>
    {/if}
</span>
