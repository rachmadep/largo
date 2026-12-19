import '../css/app.css';
import { createInertiaApp, socketId } from '@inertiajs/svelte';
import { echo } from '@inertiajs/svelte/echo';
import { configureEcho, echo as resolveEcho, echoIsConfigured } from '@laravel/echo-svelte';

if (typeof window !== 'undefined' && import.meta.env.VITE_REVERB_APP_KEY) {
    configureEcho({
        broadcaster: 'reverb',
        namespace: false,
    });

    socketId.resolveUsing(() => (echoIsConfigured() ? resolveEcho().socketId() : undefined));
}

void createInertiaApp({
    live: echoIsConfigured() ? echo() : undefined,
    serverHead: true,
    progress: {
        color: '#4F46E5',
    },
});

if (typeof window !== 'undefined' && 'serviceWorker' in navigator && import.meta.env.PROD) {
    window.addEventListener('load', () => {
        void navigator.serviceWorker.register('/sw.js').catch(() => {});
    });
}
