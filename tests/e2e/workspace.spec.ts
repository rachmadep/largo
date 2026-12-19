import { expect, test } from '@playwright/test';

test.describe('Largo Workspace E2E', () => {
    test('public OpenAPI spec and interactive docs are served', async ({ request, page }) => {
        const specRes = await request.get('/api/openapi.json');
        expect(specRes.status()).toBe(200);
        const spec = await specRes.json();
        expect(spec.openapi).toBe('3.1.0');
        expect(spec.paths['/v1/tasks']).toBeTruthy();

        const docsRes = await page.goto('/api/docs');
        expect(docsRes?.status()).toBe(200);
        const html = await page.content();
        expect(html).toContain('/api/openapi.json');

        // PWA manifest and service worker assets are publicly served.
        const manifestRes = await request.get('/manifest.webmanifest');
        expect(manifestRes.status()).toBe(200);
        const manifest = await manifestRes.json();
        expect(manifest.short_name).toBe('Largo');

        const swRes = await request.get('/sw.js');
        expect(swRes.status()).toBe(200);
        expect(await swRes.text()).toContain('largo-static-v1');
    });

    test('login, workspace navigation, Markdown comment, webhooks, and settings', async ({ page }) => {
        await page.goto('/login');

        // Social login buttons and forgot password link are visible.
        await expect(page.getByRole('link', { name: 'GitHub' })).toBeVisible();
        await expect(page.getByRole('link', { name: 'Google' })).toBeVisible();
        await expect(page.getByRole('link', { name: 'Forgot password?' })).toBeVisible();

        // Sign in with seeded demo account.
        await page.fill('#email', 'demo@example.com');
        await page.fill('#password', 'password');
        await page.getByRole('button', { name: 'Sign in' }).click();

        await page.waitForURL('**/dashboard**');
        await expect(page.getByRole('heading', { level: 1 })).toBeVisible();

        // Switch views: List & Calendar.
        await page.getByRole('button', { name: 'List', exact: true }).click();
        await page.waitForURL('**view=list**');

        await page.getByRole('button', { name: 'Calendar', exact: true }).click();
        await page.waitForURL('**view=calendar**');

        // Return to Board view and open a task detail drawer if available.
        await page.getByRole('button', { name: 'Board', exact: true }).click();
        await page.waitForURL('**/dashboard**');

        const firstTaskCard = page.locator('article[draggable="true"]').first();
        if (await firstTaskCard.isVisible()) {
            await firstTaskCard.locator('button').first().click();
            const commentBox = page.locator('textarea[name="body"]');
            if (await commentBox.isVisible()) {
                const marker = `e2e_md_${Date.now()}`;
                await commentBox.fill(`**E2E Bold** and \`${marker}\``);
                await page.getByRole('button', { name: 'Post comment' }).click();
                await expect(page.locator('strong', { hasText: 'E2E Bold' }).first()).toBeVisible();
                await expect(page.locator('code', { hasText: marker }).first()).toBeVisible();
            }
        }

        // Navigate across key workspace sections.
        for (const [path, heading] of [
            ['/projects', 'Projects'],
            ['/workspaces', 'Workspaces'],
            ['/templates', 'Templates'],
            ['/insights', 'Insights'],
            ['/automations', 'Automations'],
            ['/webhooks', 'Webhooks'],
        ] as const) {
            await page.goto(path);
            await expect(page.getByRole('heading', { level: 1 })).toContainText(heading);
        }

        // Verify Settings cards and API docs link.
        await page.goto('/settings');
        await expect(page.getByRole('heading', { name: 'Connected Accounts' })).toBeVisible();
        await expect(page.getByRole('heading', { name: 'Active Browser Sessions' })).toBeVisible();
        await expect(page.getByRole('heading', { name: 'Workspace Feature Flags' })).toBeVisible();
        await expect(page.getByRole('link', { name: /Interactive API Docs/i })).toHaveAttribute('href', '/api/docs');
    });
});
