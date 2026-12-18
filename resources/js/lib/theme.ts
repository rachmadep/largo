import { derived, get, writable } from 'svelte/store';

export type ThemePreference = 'system' | 'light' | 'dark';
export type ResolvedTheme = 'light' | 'dark';

const STORAGE_KEY = 'color-scheme';
const DARK_MEDIA_QUERY = '(prefers-color-scheme: dark)';
const isClient = typeof window !== 'undefined' && typeof document !== 'undefined';

function readStoredPreference(): ThemePreference {
    if (!isClient) {
        return 'system';
    }
    try {
        const stored = window.localStorage.getItem(STORAGE_KEY);
        if (stored === 'light' || stored === 'dark') {
            return stored;
        }
    } catch {
        // Ignore storage read failures in restricted contexts.
    }
    return 'system';
}

function readSystemTheme(): ResolvedTheme {
    if (!isClient || typeof window.matchMedia !== 'function') {
        return 'light';
    }
    return window.matchMedia(DARK_MEDIA_QUERY).matches ? 'dark' : 'light';
}

function syncDocumentMeta(preference: ThemePreference, resolved: ResolvedTheme): void {
    if (!isClient) {
        return;
    }
    const colorSchemeMeta = document.querySelector('meta[name="color-scheme"]');
    if (colorSchemeMeta) {
        colorSchemeMeta.setAttribute('content', preference === 'system' ? 'light dark' : preference);
    }
    const themeColorMeta = document.querySelector('meta[name="theme-color"]');
    if (themeColorMeta) {
        themeColorMeta.setAttribute('content', resolved === 'dark' ? '#09090B' : '#F8FAFC');
    }
}

export const themePreference = writable<ThemePreference>(readStoredPreference());
export const systemTheme = writable<ResolvedTheme>(readSystemTheme());

export const resolvedTheme = derived<[typeof themePreference, typeof systemTheme], ResolvedTheme>(
    [themePreference, systemTheme],
    ([$preference, $system]) => ($preference === 'system' ? $system : $preference),
);

if (isClient) {
    syncDocumentMeta(get(themePreference), get(resolvedTheme));

    if (typeof window.matchMedia === 'function') {
        const mediaQuery = window.matchMedia(DARK_MEDIA_QUERY);
        const handleSystemChange = (event: MediaQueryListEvent) => {
            const nextSystem: ResolvedTheme = event.matches ? 'dark' : 'light';
            systemTheme.set(nextSystem);
            const pref = get(themePreference);
            syncDocumentMeta(pref, pref === 'system' ? nextSystem : pref);
        };
        mediaQuery.addEventListener('change', handleSystemChange);
    }

    window.addEventListener('storage', (event: StorageEvent) => {
        if (event.key !== STORAGE_KEY) {
            return;
        }
        const nextPref: ThemePreference =
            event.newValue === 'light' || event.newValue === 'dark' ? event.newValue : 'system';
        themePreference.set(nextPref);
        const sys = get(systemTheme);
        syncDocumentMeta(nextPref, nextPref === 'system' ? sys : nextPref);
    });
}

export function setTheme(next: ThemePreference): void {
    if (isClient) {
        try {
            if (next === 'system') {
                window.localStorage.removeItem(STORAGE_KEY);
            } else {
                window.localStorage.setItem(STORAGE_KEY, next);
            }
        } catch {
            // Keep applying the theme to the page even when persistence fails.
        }
    }
    themePreference.set(next);
    const resolved: ResolvedTheme = next === 'system' ? get(systemTheme) : next;
    syncDocumentMeta(next, resolved);
}

export function toggleTheme(): void {
    const currentResolved = get(resolvedTheme);
    const currentSystem = get(systemTheme);
    const target: ResolvedTheme = currentResolved === 'dark' ? 'light' : 'dark';

    if (target === currentSystem) {
        setTheme('system');
        return;
    }
    setTheme(target);
}
