import { get, writable } from 'svelte/store';

export const commandPaletteOpen = writable(false);
export const shortcutsModalOpen = writable(false);

export function openCommandPalette(): void {
    shortcutsModalOpen.set(false);
    commandPaletteOpen.set(true);
}

export function closeCommandPalette(): void {
    commandPaletteOpen.set(false);
}

export function toggleCommandPalette(): void {
    if (get(commandPaletteOpen)) {
        closeCommandPalette();
        return;
    }
    openCommandPalette();
}

export function openShortcutsModal(): void {
    commandPaletteOpen.set(false);
    shortcutsModalOpen.set(true);
}

export function closeShortcutsModal(): void {
    shortcutsModalOpen.set(false);
}

export function toggleShortcutsModal(): void {
    if (get(shortcutsModalOpen)) {
        closeShortcutsModal();
        return;
    }
    openShortcutsModal();
}

export function triggerNewTask(currentUrl: string, visit: (url: string) => void): void {
    closeCommandPalette();
    closeShortcutsModal();

    if (currentUrl.startsWith('/dashboard') && typeof window !== 'undefined') {
        window.dispatchEvent(new CustomEvent('largo:new-task'));
        return;
    }
    visit('/dashboard?create=1');
}
