<script lang="ts">
    import { Form, Link, router, usePage } from '@inertiajs/svelte';
    import ProjectMembersModal from '@/components/ProjectMembersModal.svelte';
    import AppLayout from '@/layouts/AppLayout.svelte';
    import { getProjectColorStyle } from '@/lib/projectColors';
    import type { Project, ProjectColor, SharedProps } from '@/types';

    interface Props {
        projects: Project[];
        colors: ProjectColor[];
    }

    let { projects, colors }: Props = $props();
    const page = usePage<SharedProps>();
    const currentUser = $derived(page.props.auth?.user ?? null);

    let modalOpen = $state(false);
    let editingProject = $state<Project | null>(null);
    let selectedColor = $state<ProjectColor>('indigo');
    let deletingId = $state<number | null>(null);
    let membersProjectId = $state<number | null>(null);
    let newLabelName = $state<Record<number, string>>({});
    let newLabelColor = $state<Record<number, string>>({});
    let addingLabelFor = $state<number | null>(null);

    function createLabel(event: SubmitEvent, project: Project) {
        event.preventDefault();
        const name = (newLabelName[project.id] ?? '').trim();
        if (!name) return;
        addingLabelFor = project.id;
        router.post(
            `/projects/${project.id}/labels`,
            {
                name,
                color: newLabelColor[project.id] || project.color || 'indigo',
            },
            {
                preserveScroll: true,
                onSuccess: () => {
                    newLabelName = { ...newLabelName, [project.id]: '' };
                },
                onFinish: () => {
                    addingLabelFor = null;
                },
            },
        );
    }

    function deleteLabel(project: Project, labelId: number) {
        router.delete(`/projects/${project.id}/labels/${labelId}`, {
            preserveScroll: true,
        });
    }

    const membersProject = $derived(
        membersProjectId ? (projects.find((p) => p.id === membersProjectId) ?? null) : null,
    );

    function canEditProject(project: Project): boolean {
        if (!currentUser) return false;
        if (project.user_id === currentUser.id) return true;
        return (project.members ?? []).some((m) => m.user_id === currentUser.id && m.role === 'admin');
    }

    function isProjectOwner(project: Project): boolean {
        return Boolean(currentUser && project.user_id === currentUser.id);
    }

    function collaboratorCount(project: Project): number {
        return 1 + (project.members?.length ?? 0);
    }

    function openCreateModal() {
        editingProject = null;
        selectedColor = 'indigo';
        modalOpen = true;
    }

    function openEditModal(project: Project) {
        editingProject = project;
        selectedColor = project.color || 'indigo';
        modalOpen = true;
    }

    function closeModal() {
        modalOpen = false;
        editingProject = null;
    }

    function handleDelete(project: Project) {
        if (
            !window.confirm(
                `Delete project "${project.name}"? Existing tasks will remain in your workspace as Uncategorized.`,
            )
        ) {
            return;
        }
        deletingId = project.id;
        router.delete(`/projects/${project.id}`, {
            preserveScroll: true,
            onFinish: () => {
                deletingId = null;
            },
        });
    }
</script>

<AppLayout title="Projects" description="Organize your workspace tasks into focused categories">
    {#snippet actions()}
        <button
            type="button"
            onclick={openCreateModal}
            class="inline-flex items-center gap-1.5 rounded-lg bg-zinc-900 px-3.5 py-2 text-sm font-medium text-white shadow-xs transition hover:bg-zinc-800 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-white"
        >
            <svg class="h-4 w-4" viewBox="0 0 20 20" fill="currentColor">
                <path d="M10.75 4.75a.75.75 0 0 0-1.5 0v4.5h-4.5a.75.75 0 0 0 0 1.5h4.5v4.5a.75.75 0 0 0 1.5 0v-4.5h4.5a.75.75 0 0 0 0-1.5h-4.5v-4.5Z" />
            </svg>
            <span>New Project</span>
        </button>
    {/snippet}

    {#if projects.length === 0}
        <div class="rounded-2xl border border-dashed border-zinc-300 bg-white p-12 text-center dark:border-zinc-800 dark:bg-[#141413]">
            <p class="text-base font-medium text-zinc-900 dark:text-zinc-100">No projects yet</p>
            <p class="mt-1 text-sm text-zinc-500 dark:text-zinc-400">
                Create projects to group related tasks and filter your Kanban board.
            </p>
            <button
                type="button"
                onclick={openCreateModal}
                class="mt-4 rounded-lg bg-zinc-900 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-800 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-white"
            >
                Create your first project
            </button>
        </div>
    {:else}
        <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {#each projects as project (project.id)}
                {@const style = getProjectColorStyle(project.color)}
                {@const taskCount = project.tasks_count ?? 0}
                <article class="flex flex-col overflow-hidden rounded-2xl border border-zinc-200 bg-white transition hover:border-zinc-300 dark:border-zinc-800 dark:bg-[#141413] dark:hover:border-zinc-700">
                    <div class={`h-1.5 w-full ${style.bar}`}></div>
                    <div class="flex flex-1 flex-col justify-between p-5">
                        <div>
                            <div class="flex items-start justify-between gap-3">
                                <div class="flex min-w-0 items-center gap-2.5">
                                    <span class={`h-2.5 w-2.5 shrink-0 rounded-full ${style.dot}`}></span>
                                    <h2 class="truncate text-base font-semibold tracking-tight text-zinc-900 dark:text-zinc-100">
                                        {project.name}
                                    </h2>
                                </div>
                                <span class={`shrink-0 rounded-full border px-2.5 py-0.5 text-xs font-medium ${style.badge}`}>
                                    {taskCount} {taskCount === 1 ? 'task' : 'tasks'}
                                </span>
                            </div>

                            <p class="mt-2.5 line-clamp-2 text-sm text-zinc-600 dark:text-zinc-400">
                                {project.description || 'No description provided.'}
                            </p>

                            <div class="mt-3 flex flex-wrap items-center gap-2 text-xs text-zinc-500 dark:text-zinc-400">
                                {#if !isProjectOwner(project)}
                                    <span class="rounded-full border border-indigo-200 bg-indigo-50 px-2 py-0.5 text-[11px] font-medium text-indigo-700 dark:border-indigo-500/30 dark:bg-indigo-500/15 dark:text-indigo-300">
                                        Shared by {project.user?.name ?? 'Owner'}
                                    </span>
                                {/if}
                                <span>
                                    {collaboratorCount(project)} {collaboratorCount(project) === 1 ? 'member' : 'members'}
                                </span>
                                <span>·</span>
                                <span>{(project.labels ?? []).length} labels</span>
                            </div>

                            <!-- Project Labels -->
                            <div class="mt-3 space-y-2 border-t border-zinc-100 pt-3 dark:border-zinc-800/80">
                                <div class="flex flex-wrap gap-1.5">
                                    {#if (project.labels ?? []).length === 0}
                                        <span class="text-[11px] text-zinc-400">No labels yet</span>
                                    {:else}
                                        {#each project.labels ?? [] as lbl (lbl.id)}
                                            {@const lblStyle = getProjectColorStyle(lbl.color)}
                                            <span class={`inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-[11px] font-medium ${lblStyle.badge}`}>
                                                <span class={`h-1.5 w-1.5 rounded-full ${lblStyle.dot}`}></span>
                                                <span>{lbl.name}</span>
                                                {#if canEditProject(project)}
                                                    <button
                                                        type="button"
                                                        aria-label={`Remove label ${lbl.name}`}
                                                        onclick={() => deleteLabel(project, lbl.id)}
                                                        class="ml-0.5 rounded-full px-0.5 opacity-70 hover:opacity-100"
                                                    >
                                                        ×
                                                    </button>
                                                {/if}
                                            </span>
                                        {/each}
                                    {/if}
                                </div>

                                {#if canEditProject(project)}
                                    <form onsubmit={(e) => createLabel(e, project)} class="flex items-center gap-1.5">
                                        <input
                                            type="text"
                                            placeholder="Add label..."
                                            value={newLabelName[project.id] ?? ''}
                                            oninput={(e) => (newLabelName = { ...newLabelName, [project.id]: e.currentTarget.value })}
                                            class="min-w-0 flex-1 rounded-lg border border-zinc-200 bg-zinc-50 px-2.5 py-1 text-xs text-zinc-900 focus:border-indigo-500 focus:bg-white focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                                        />
                                        <select
                                            aria-label={`Label color for ${project.name}`}
                                            value={newLabelColor[project.id] ?? project.color}
                                            onchange={(e) => (newLabelColor = { ...newLabelColor, [project.id]: e.currentTarget.value })}
                                            class="rounded-lg border border-zinc-200 bg-zinc-50 px-1.5 py-1 text-xs text-zinc-700 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200"
                                        >
                                            {#each colors as c (c)}
                                                <option value={c}>{c}</option>
                                            {/each}
                                        </select>
                                        <button
                                            type="submit"
                                            disabled={addingLabelFor === project.id}
                                            class="rounded-lg border border-zinc-200 bg-white px-2.5 py-1 text-xs font-medium text-zinc-700 hover:bg-zinc-50 disabled:opacity-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200"
                                        >
                                            +
                                        </button>
                                    </form>
                                {/if}
                            </div>
                        </div>

                        <div class="mt-5 flex items-center justify-between gap-2 border-t border-zinc-100 pt-4 dark:border-zinc-800">
                            <Link
                                href={`/dashboard?project_id=${project.id}`}
                                class="inline-flex items-center gap-1 text-xs font-medium text-zinc-900 underline underline-offset-4 hover:text-zinc-600 dark:text-zinc-100 dark:hover:text-zinc-300"
                            >
                                Open Board →
                            </Link>

                            <div class="flex items-center gap-1.5">
                                <button
                                    type="button"
                                    onclick={() => (membersProjectId = project.id)}
                                    class="rounded-lg border border-zinc-200 bg-white px-2.5 py-1 text-xs font-medium text-zinc-700 transition hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800"
                                >
                                    Members
                                </button>
                                {#if canEditProject(project)}
                                    <button
                                        type="button"
                                        onclick={() => openEditModal(project)}
                                        class="rounded-lg border border-zinc-200 bg-white px-2.5 py-1 text-xs font-medium text-zinc-700 transition hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800"
                                    >
                                        Edit
                                    </button>
                                {/if}
                                {#if isProjectOwner(project)}
                                    <button
                                        type="button"
                                        disabled={deletingId === project.id}
                                        onclick={() => handleDelete(project)}
                                        class="rounded-lg border border-rose-200 bg-rose-50 px-2.5 py-1 text-xs font-medium text-rose-700 transition hover:bg-rose-100 disabled:opacity-50 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300 dark:hover:bg-rose-950/80"
                                    >
                                        {deletingId === project.id ? 'Deleting...' : 'Delete'}
                                    </button>
                                {/if}
                            </div>
                        </div>
                    </div>
                </article>
            {/each}
        </div>
    {/if}

    {#if modalOpen}
        <div class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-950/60 p-4 backdrop-blur-xs">
            <div class="w-full max-w-md rounded-2xl border border-zinc-200 bg-white p-6 shadow-xl dark:border-zinc-800 dark:bg-[#141413]">
                <div class="mb-5 flex items-center justify-between">
                    <h2 class="text-lg font-semibold tracking-tight">
                        {editingProject ? 'Edit Project' : 'Create Project'}
                    </h2>
                    <button
                        type="button"
                        onclick={closeModal}
                        class="rounded-lg p-1.5 text-zinc-500 hover:bg-zinc-100 dark:text-zinc-400 dark:hover:bg-zinc-800"
                        aria-label="Close modal"
                    >
                        <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                            <path d="M6.28 5.22a.75.75 0 0 0-1.06 1.06L8.94 10l-3.72 3.72a.75.75 0 1 0 1.06 1.06L10 11.06l3.72 3.72a.75.75 0 1 0 1.06-1.06L11.06 10l3.72-3.72a.75.75 0 0 0-1.06-1.06L10 8.94 6.28 5.22Z" />
                        </svg>
                    </button>
                </div>

                {#key editingProject ? `edit-project-${editingProject.id}` : 'create-project'}
                    <Form
                        action={editingProject ? `/projects/${editingProject.id}` : '/projects'}
                        method={editingProject ? 'patch' : 'post'}
                        onSuccess={closeModal}
                        options={{ preserveScroll: true }}
                        class="space-y-4"
                    >
                        {#snippet children({ errors, processing })}
                            <div>
                                <label
                                    for="project-name"
                                    class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300"
                                >
                                    Project Name
                                </label>
                                <input
                                    id="project-name"
                                    name="name"
                                    type="text"
                                    required
                                    value={editingProject?.name ?? ''}
                                    placeholder="e.g., Mobile App Launch"
                                    class="w-full rounded-lg border border-zinc-300 bg-white px-3.5 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                                />
                                {#if errors.name}
                                    <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.name}</p>
                                {/if}
                            </div>

                            <div>
                                <label
                                    for="project-description"
                                    class="mb-1.5 block text-sm font-medium text-zinc-700 dark:text-zinc-300"
                                >
                                    Description
                                </label>
                                <textarea
                                    id="project-description"
                                    name="description"
                                    rows={3}
                                    value={editingProject?.description ?? ''}
                                    placeholder="Optional scope or goals..."
                                    class="w-full rounded-lg border border-zinc-300 bg-white px-3.5 py-2 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100"
                                ></textarea>
                                {#if errors.description}
                                    <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.description}</p>
                                {/if}
                            </div>

                            <div>
                                <span class="mb-2 block text-sm font-medium text-zinc-700 dark:text-zinc-300">
                                    Color Label
                                </span>
                                <div class="flex flex-wrap gap-2.5">
                                    {#each colors as color (color)}
                                        {@const style = getProjectColorStyle(color)}
                                        <label class="cursor-pointer">
                                            <input
                                                type="radio"
                                                name="color"
                                                value={color}
                                                bind:group={selectedColor}
                                                class="sr-only"
                                            />
                                            <span
                                                title={style.label}
                                                class={`flex h-8 w-8 items-center justify-center rounded-full transition ${style.dot} ${
                                                    selectedColor === color
                                                        ? `ring-2 ring-offset-2 ring-offset-white dark:ring-offset-[#141413] ${style.ring}`
                                                        : 'opacity-70 hover:opacity-100'
                                                }`}
                                            >
                                                {#if selectedColor === color}
                                                    <svg class="h-4 w-4 text-white" viewBox="0 0 20 20" fill="currentColor">
                                                        <path
                                                            fill-rule="evenodd"
                                                            d="M16.704 4.153a.75.75 0 0 1 .143 1.052l-8 10.5a.75.75 0 0 1-1.127.075l-4.5-4.5a.75.75 0 0 1 1.06-1.06l3.894 3.893 7.48-9.817a.75.75 0 0 1 1.05-.143Z"
                                                            clip-rule="evenodd"
                                                        />
                                                    </svg>
                                                {/if}
                                            </span>
                                        </label>
                                    {/each}
                                </div>
                                {#if errors.color}
                                    <p class="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.color}</p>
                                {/if}
                            </div>

                            <div class="flex items-center justify-end gap-2 pt-3">
                                <button
                                    type="button"
                                    onclick={closeModal}
                                    class="rounded-lg border border-zinc-200 bg-white px-4 py-2 text-sm font-medium text-zinc-700 hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800"
                                >
                                    Cancel
                                </button>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    class="rounded-lg bg-zinc-900 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-800 disabled:opacity-60 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-white"
                                >
                                    {processing ? 'Saving...' : editingProject ? 'Save changes' : 'Create project'}
                                </button>
                            </div>
                        {/snippet}
                    </Form>
                {/key}
            </div>
        </div>
    {/if}
    <ProjectMembersModal
        project={membersProject}
        currentUserId={currentUser?.id ?? null}
        onClose={() => (membersProjectId = null)}
    />
</AppLayout>
