<script lang="ts">
    import { echo as resolveEcho, echoIsConfigured } from '@laravel/echo-svelte';

    interface PresenceMember {
        id: number;
        name: string;
        email?: string;
    }

    interface Props {
        projectId: number;
    }

    let { projectId }: Props = $props();
    let onlineMembers = $state<PresenceMember[]>([]);

    function normalizeMember(raw: unknown): PresenceMember | null {
        if (!raw || typeof raw !== 'object') {
            return null;
        }
        const record = raw as Record<string, unknown>;
        const info =
            record.info && typeof record.info === 'object'
                ? (record.info as Record<string, unknown>)
                : record;
        const id = Number(info.id ?? record.id);
        const name = typeof info.name === 'string' ? info.name : '';
        const email = typeof info.email === 'string' ? info.email : undefined;
        if (!Number.isFinite(id) || id <= 0 || !name) {
            return null;
        }
        return { id, name, email };
    }

    function initialsFor(name: string): string {
        return name
            .split(' ')
            .filter(Boolean)
            .slice(0, 2)
            .map((part) => part[0]?.toUpperCase() ?? '')
            .join('');
    }

    $effect(() => {
        const currentProjectId = projectId;
        onlineMembers = [];

        if (!currentProjectId || !echoIsConfigured()) {
            return;
        }

        const channelName = `project.${currentProjectId}`;
        const echoInstance = resolveEcho();
        const channel = echoInstance.join(channelName);

        channel
            .here((members: unknown[]) => {
                const deduped = new Map<number, PresenceMember>();
                for (const raw of members) {
                    const parsed = normalizeMember(raw);
                    if (parsed) {
                        deduped.set(parsed.id, parsed);
                    }
                }
                onlineMembers = [...deduped.values()];
            })
            .joining((raw: unknown) => {
                const parsed = normalizeMember(raw);
                if (!parsed) return;
                onlineMembers = [...onlineMembers.filter((m) => m.id !== parsed.id), parsed];
            })
            .leaving((raw: unknown) => {
                const parsed = normalizeMember(raw);
                if (!parsed) return;
                onlineMembers = onlineMembers.filter((m) => m.id !== parsed.id);
            });

        return () => {
            echoInstance.leave(channelName);
        };
    });
</script>

{#if onlineMembers.length > 0}
    <div
        class="inline-flex items-center gap-2 rounded-full border border-emerald-200/80 bg-emerald-50/70 px-2.5 py-1 text-xs font-medium text-emerald-800 dark:border-emerald-900/60 dark:bg-emerald-950/40 dark:text-emerald-300"
        title={`Online now: ${onlineMembers.map((m) => m.name).join(', ')}`}
    >
        <span class="h-1.5 w-1.5 animate-pulse rounded-full bg-emerald-500"></span>
        <div class="flex -space-x-1.5">
            {#each onlineMembers.slice(0, 4) as member (member.id)}
                <span
                    class="flex h-5 w-5 items-center justify-center rounded-full bg-gradient-to-br from-indigo-600 to-sky-500 text-[9px] font-bold text-white ring-2 ring-white dark:ring-[#121215]"
                    title={member.name}
                >
                    {initialsFor(member.name)}
                </span>
            {/each}
        </div>
        <span>{onlineMembers.length} online</span>
    </div>
{/if}
