// tenantkit: generated, do not edit
import { expect, test } from '@playwright/test';
import { sessionCookie } from './env';

// Runs after scripts/ui-e2e.sh has stopped the API.
test('/healthz/api fails while the API is down; /healthz still answers', async ({ request }) => {
	expect((await request.get('/healthz', { maxRedirects: 0 })).status()).toBe(200);
	expect((await request.get('/healthz/api', { maxRedirects: 0 })).status()).not.toBe(200);
});

// 401 would say that the session ended: with the API down nobody knows.
test('/api/session answers 503 for a session the API cannot be asked about', async ({ request }) => {
	const headers = { cookie: `${sessionCookie}=${'S'.repeat(42)}A` };
	expect((await request.get('/api/session', { headers, maxRedirects: 0 })).status()).toBe(503);
	expect((await request.get('/api/session', { maxRedirects: 0 })).status()).toBe(401);
});
