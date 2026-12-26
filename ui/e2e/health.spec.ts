// tenantkit: generated, do not edit
import { expect, test } from '@playwright/test';

test('/healthz and /healthz/api answer 200 while the API is up', async ({ request }) => {
	expect((await request.get('/healthz', { maxRedirects: 0 })).status()).toBe(200);
	expect((await request.get('/healthz/api', { maxRedirects: 0 })).status()).toBe(200);
});

// A browser asks for it by itself wherever a page names no icon, also before anybody has signed in.
test('/favicon.ico is no error and no page', async ({ request }) => {
	const icon = await request.get('/favicon.ico');
	expect(icon.ok()).toBe(true);
	expect(icon.headers()['content-type'] ?? '').not.toContain('text/html');
});
