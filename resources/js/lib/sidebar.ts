import { get, writable } from 'svelte/store';

const STORAGE_KEY = 'largo-sidebar-collapsed';
const isClient = typeof window !== 'undefined';

function readStoredCollapsed(): boolean {
    if (!isClient) {
        return false;
    }
    try {
        return window.localStorage.getItem(STORAGE_KEY) === 'true';
    } catch {
        return false;
    }
}

export const sidebarCollapsed = writable<boolean>(readStoredCollapsed());

if (isClient) {
    window.addEventListener('storage', (event: StorageEvent) => {
        if (event.key !== STORAGE_KEY) {
            return;
        }
        sidebarCollapsed.set(event.newValue === 'true');
    });
}

export function setSidebarCollapsed(collapsed: boolean): void {
    if (isClient) {
        try {
            window.localStorage.setItem(STORAGE_KEY, String(collapsed));
        } catch {
            // Ignore storage write failures in restricted contexts.
        }
    }
    sidebarCollapsed.set(collapsed);
}

export function toggleSidebar(): void {
    setSidebarCollapsed(!get(sidebarCollapsed));
}
