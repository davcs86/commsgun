import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { appSender, enqueue, floor, recipients, sideways, tag } from './commsgun';
import { person, signIn } from './env';
import { viewport, WIDTHS } from './views';

// The message list and detail (legacy e2e/messages.spec.ts) against the API this checkout builds; each test's messages
// carry its own tag. Attempts that fail, held and hostile messages need what only the legacy stub could make.

const PAGE_SIZE = 50;
const rows = (page: Page) => page.getByTestId('message');

/** Waits until the worker has sent every message of the list at path. */
async function allSent(page: Page, path: string, n: number) {
	await expect(async () => {
		await page.goto(path);
		await expect(rows(page).filter({ hasText: 'sent' })).toHaveCount(n, { timeout: 1000 });
	}).toPass({ timeout: 20_000 });
}

test.beforeEach(async ({ page }) => {
	await signIn(page, person);
});

test('each message is a row with state, channel, recipient, app, sender, attempts and time', async ({
	page
}) => {
	const t = tag();
	await enqueue(recipients(t, 1));
	await page.setViewportSize(viewport(390));
	await allSent(page, `/messages?recipient=${t}`, 1);
	await expect(page.getByRole('heading', { level: 1, name: 'Messages' })).toBeVisible();
	await expect(page).toHaveTitle('Messages');
	const row = rows(page).first();
	await expect(row.getByTestId('state-badge')).toHaveText('sent');
	await expect(row).toContainText('Email');
	await expect(row).toContainText(`${t}-0@example.test`);
	await expect(row).toContainText(`app · from ${appSender} · 1 attempt`);
	await expect(row.locator('time')).toHaveAttribute('datetime', /^\d{4}-\d{2}-\d{2}T/);
	expect(await sideways(page)).toBe(0);
});

test('the list honours the URL filters and sends them to the API', async ({ page }) => {
	const t = tag();
	await enqueue([`${tag()}@example.test`]);
	await enqueue(recipients(t, 2));
	await page.goto(`/messages?range=7d&channel=email&app=app&recipient=${t}`);
	await expect(rows(page)).toHaveCount(2);
	for (const row of await rows(page).all()) await expect(row).toContainText(t);
	await expect(
		page.getByRole('navigation', { name: 'Range' }).getByRole('link', { name: '7d' })
	).toHaveAttribute('aria-current', 'page');
	await expect(page.getByText('Filters · 3', { exact: true })).toBeVisible();

	for (const filter of [
		'channel=sms',
		'app=nobody',
		'state=bounced',
		'error_type=timeout',
		'sender=nobody'
	]) {
		await page.goto(`/messages?${filter}&recipient=${t}`);
		await expect(page.getByText('No messages match these filters'), filter).toBeVisible();
	}
	await allSent(
		page,
		`/messages?state=sent&sender=${encodeURIComponent(appSender)}&recipient=${t}`,
		2
	);
});

test('range chips keep the list path and drop the cursor', async ({ page }) => {
	await page.goto('/messages?cursor=50');
	await page
		.getByRole('navigation', { name: 'Range' })
		.getByRole('link', { name: '3d', exact: true })
		.click();
	await expect(page).toHaveURL(/\/messages\?range=3d$/);
});

test('Older loads the next page with its cursor and is gone on the last page', async ({ page }) => {
	test.setTimeout(150_000);
	const t = tag();
	const ids = await enqueue(recipients(t, PAGE_SIZE + 1));
	await page.goto(`/messages?recipient=${t}`);
	await expect(rows(page)).toHaveCount(PAGE_SIZE);
	const first = await rows(page).evaluateAll((as) => as.map((a) => a.getAttribute('href')));
	await expect(page.getByRole('link', { name: 'Newest' })).toHaveCount(0);
	await page.getByRole('link', { name: 'Older' }).click();
	await expect(page).toHaveURL(new RegExp(`/messages\\?range=1h&recipient=${t}&cursor=`));
	await expect(rows(page)).toHaveCount(1);
	// The one message the first page left out.
	const rest = await rows(page).first().getAttribute('href');
	expect(ids.map((id) => `/messages/${id}`)).toContain(rest);
	expect(first).not.toContain(rest);
	await expect(page.getByRole('link', { name: 'Older' })).toHaveCount(0);
	await page.getByRole('link', { name: 'Newest' }).click();
	await expect(page).toHaveURL(new RegExp(`/messages\\?range=1h&recipient=${t}$`));
	await expect(rows(page)).toHaveCount(PAGE_SIZE);
});

test('an invalid cursor shows the API error, not a 500', async ({ page }) => {
	const response = await page.goto('/messages?cursor=garbage');
	expect(response?.status()).toBe(200);
	await expect(page.getByText('The delivery API returned an error')).toBeVisible();
	await expect(page.getByRole('link', { name: 'Retry' })).toHaveAttribute(
		'href',
		'/messages?cursor=garbage'
	);
});

test('no match: an empty state and no Older', async ({ page }) => {
	await page.goto(`/messages?recipient=${tag()}`);
	await expect(page.getByText('No messages match these filters')).toBeVisible();
	await expect(page.getByRole('link', { name: 'Older' })).toHaveCount(0);
});

test('a row opens the detail page with metadata, timeline and attempts', async ({ page }) => {
	const t = tag();
	const [id] = await enqueue(recipients(t, 1));
	await allSent(page, `/messages?recipient=${t}`, 1);
	await rows(page).first().click();
	await expect(page).toHaveURL(`/messages/${id}`);
	await expect(page.getByRole('heading', { level: 1, name: 'Message' })).toBeVisible();
	await expect(page.getByTestId('state-badge')).toHaveText('sent');
	await expect(page.getByText('Email', { exact: true })).toBeVisible();

	const meta = page.getByTestId('metadata');
	const field = (label: string) =>
		meta
			.locator('div', { has: page.getByText(label, { exact: true }) })
			.locator('dd')
			.first();
	await expect(field('ID')).toHaveText(id);
	await expect(field('Request ID')).not.toHaveText('');
	await expect(field('App')).toHaveText('app');
	await expect(field('Recipient')).toHaveText(`${t}-0@example.test`);
	await expect(field('Sender')).toHaveText(appSender);
	await expect(field('Source IP')).toHaveText('127.0.0.1');
	await expect(field('Provider')).toHaveText(`fake · fake-${id}`);
	await expect(field('Attempts')).toHaveText('1');
	await expect(field('Error type')).toHaveText('—');
	await expect(field('Body size')).toHaveText(/^\d+ B$/);
	await expect(field('Created').locator('time')).toBeVisible();
	await expect(field('Expires').locator('time')).toBeVisible();

	await expect(page.getByTestId('timeline').getByRole('listitem')).toHaveText([/Enqueued/, /Sent/]);
	const attempts = page.getByTestId('attempt');
	await expect(attempts).toHaveCount(1);
	await expect(attempts.first()).toContainText('Attempt 1');
	await expect(attempts.first()).toContainText(/\d+ ms/);
	await expect(attempts.first().locator('time')).toBeVisible();

	await page.getByRole('link', { name: 'Messages', exact: true }).first().click();
	await expect(page).toHaveURL(/\/messages$/);
});

test('the detail page has no body or subject section', async ({ page }) => {
	const [id] = await enqueue(recipients(tag(), 1));
	await page.goto(`/messages/${id}`);
	await expect(page.getByTestId('metadata')).toBeVisible();
	await expect(page.getByRole('heading', { name: /body|subject/i })).toHaveCount(0);
	const labels = await page.getByTestId('metadata').locator('dt').allTextContents();
	expect(labels.filter((l) => /body|subject/i.test(l))).toEqual(['Body size']);
	await expect(page.getByText('e2e', { exact: true })).toHaveCount(0);
});

for (const id of ['does-not-exist', 'bad%20id', 'x'.repeat(201)]) {
	test(`unknown id ${id.slice(0, 20)} is a 404 page with a link back to the list`, async ({
		page
	}) => {
		const response = await page.goto(`/messages/${id}`);
		expect(response?.status()).toBe(404);
		await expect(page.getByRole('heading', { level: 1, name: 'Not found' })).toBeVisible();
		await expect(page.getByRole('link', { name: 'Back to messages' })).toHaveAttribute(
			'href',
			'/messages'
		);
	});
}

test('a hostile filter is text, fires no dialog and does not widen the list', async ({ page }) => {
	let dialogs = 0;
	page.on('dialog', async (d) => {
		dialogs++;
		await d.dismiss();
	});
	const hostile = '<script>alert(1)</script>';
	await page.setViewportSize(viewport(390));
	await page.goto(`/messages?recipient=${encodeURIComponent(hostile)}`);
	await page.getByText('Filters · 1', { exact: true }).click();
	await expect(page.getByTestId('filters').getByLabel('Recipient')).toHaveValue(hostile);
	expect(dialogs).toBe(0);
	expect(await sideways(page)).toBe(0);
});

for (const theme of ['light', 'dark'] as const) {
	test.describe(`${theme} theme`, () => {
		test.use({ colorScheme: theme });

		test('the list, a page of it and a detail pass axe at every width', async ({ page }) => {
			const t = tag();
			const [id] = await enqueue(recipients(t, 1));
			for (const width of WIDTHS) {
				await page.setViewportSize(viewport(width));
				for (const path of [
					`/messages?recipient=${t}`,
					'/messages?cursor=garbage',
					`/messages/${id}`
				]) {
					await page.goto(path);
					await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
					const { violations } = await new AxeBuilder({ page }).analyze();
					expect.soft(violations, `${path} at ${width} px`).toEqual([]);
					expect.soft(await sideways(page), `${path} at ${width} px`).toBe(0);
				}
			}
		});
	});
}

test('at 390 px the list and the detail keep the floor', async ({ page }) => {
	const t = tag();
	const [id] = await enqueue(recipients(t, 1));
	await page.setViewportSize(viewport(390));
	for (const path of [`/messages?recipient=${t}`, `/messages/${id}`]) {
		await page.goto(path);
		await page.evaluate(() => document.fonts.ready);
		expect(await floor(page, 'main'), path).toEqual({ small: [], tiny: [] });
		await page.evaluate(() => (document.documentElement.style.fontSize = '200%'));
		expect(await sideways(page), `${path} at 200 % text`).toBe(0);
	}
});
