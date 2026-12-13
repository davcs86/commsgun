import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { enqueue, floor, recipients, sideways, tag } from './commsgun';
import { member, person, signIn } from './env';
import { viewport, WIDTHS } from './views';

// The overview (legacy e2e/overview.spec.ts) against the API this checkout builds. Every test's messages carry its own
// tag, and a recipient filter on it shows only them; scenarios only the legacy stub could make (a paused provider,
// final outcomes, failing endpoints) are unit tests (src/lib/*.test.ts) or the kit's api-down project.

const COMPACT_TIME = (zone: string) =>
	new RegExp(`^(\\d{4}-\\d{2}-\\d{2} )?\\d{2}:\\d{2} ${zone}$`);

const tile = (page: Page, label: string) =>
	page.getByTestId('stat-tiles').locator('div', { has: page.getByText(label, { exact: true }) });
const tileValue = (page: Page, label: string) => tile(page, label).locator('dd').first();
const chip = (page: Page, range: string) =>
	page.getByRole('navigation', { name: 'Range' }).getByRole('link', { name: range, exact: true });
const filters = (page: Page) => page.getByTestId('filters');
const dataRequests = (page: Page) => {
	const seen: string[] = [];
	page.on('request', (r) => {
		if (r.url().includes('__data.json')) seen.push(r.url());
	});
	return seen;
};

/** Waits until the worker has handed every message to the fake provider: Sent shows n. */
async function sentShows(page: Page, path: string, n: number) {
	await expect(async () => {
		await page.goto(path);
		await expect(tileValue(page, 'Sent')).toHaveText(String(n), { timeout: 1000 });
	}).toPass({ timeout: 20_000 });
}

test.beforeEach(async ({ page }) => {
	await signIn(page, person);
});

test('default view: 1h is the current range and the tiles show the filtered totals', async ({
	page
}) => {
	const t = tag();
	await enqueue([`${tag()}@example.test`]);
	await enqueue(recipients(t, 3));
	await sentShows(page, `/?recipient=${t}`, 3);
	await expect(page.getByRole('heading', { level: 1, name: 'Overview' })).toBeVisible();
	await expect(page).toHaveTitle('Overview');
	await expect(chip(page, '1h')).toHaveAttribute('aria-current', 'page');
	await expect(chip(page, '7d')).not.toHaveAttribute('aria-current');
	for (const [label, value] of [
		['Delivered', '0'],
		['Queued', '0'],
		['Bounced', '0'],
		['Failed', '0'],
		['Retries', '0']
	]) {
		await expect(tileValue(page, label)).toHaveText(value);
	}
	await expect(
		page.getByText('Sent = accepted by the provider; Delivered = confirmed later')
	).toBeVisible();
	const apps = page.getByRole('region', { name: 'By app' });
	await expect(apps.getByRole('listitem').filter({ hasText: 'app' })).toContainText('3');
	await expect(page.getByRole('region', { name: 'Errors by type' })).toContainText(
		'None in this range'
	);
	// Sent is not a final outcome: the chart says so instead of drawing an empty plot.
	await expect(page.getByTestId('outcome-chart')).toContainText('No outcomes yet in this range');
});

test('tapping 7d keeps the filters and makes 7d the current range', async ({ page }) => {
	await page.goto('/?channel=email');
	await chip(page, '7d').click();
	await expect(page).toHaveURL(/\/\?range=7d&channel=email$/);
	await expect(chip(page, '7d')).toHaveAttribute('aria-current', 'page');
	await expect(chip(page, '1h')).not.toHaveAttribute('aria-current');
});

test('the filters put channel, app and recipient in the URL and reach the API; Clear and Back work', async ({
	page
}) => {
	const t = tag();
	await enqueue(recipients(t, 2));
	await sentShows(page, `/?recipient=${t}`, 2);
	await page.goto('/');
	await page.waitForLoadState('networkidle');
	await page.getByText('Filters', { exact: true }).click();
	await filters(page).getByLabel('Message type').selectOption('email');
	await filters(page).getByLabel('Subscriber app').selectOption('app');
	await filters(page).getByLabel('Recipient').fill(t);
	await filters(page).getByRole('button', { name: 'Apply' }).click();

	await expect(page).toHaveURL(new RegExp(`/\\?range=1h&channel=email&app=app&recipient=${t}$`));
	await expect(page.getByText('Filters · 3', { exact: true })).toBeVisible();
	await expect(tileValue(page, 'Sent')).toHaveText('2');

	await page.getByText('Filters · 3', { exact: true }).click();
	await filters(page).getByRole('link', { name: 'Clear' }).click();
	await expect(page).toHaveURL(/\/\?range=1h$/);
	await expect(page.getByText('Filters', { exact: true })).toBeVisible();

	await page.goBack();
	await expect(page).toHaveURL(new RegExp(`channel=email&app=app&recipient=${t}$`));
	await expect(page.getByText('Filters · 3', { exact: true })).toBeVisible();
});

test('state, error type and sender land in the URL and narrow what the API counts', async ({
	page
}) => {
	const t = tag();
	await enqueue(recipients(t, 1));
	await sentShows(page, `/?recipient=${t}`, 1);
	await page.waitForLoadState('networkidle');
	await page.getByText('Filters · 1', { exact: true }).click();
	await filters(page).getByLabel('Sender').fill('nobody@');
	await filters(page).getByRole('button', { name: 'Apply' }).click();
	await expect(page).toHaveURL(new RegExp(`/\\?range=1h&sender=nobody%40&recipient=${t}$`));
	await expect(tileValue(page, 'Sent')).toHaveText('0');

	await page.goto(`/?state=bounced&error_type=timeout&recipient=${t}`);
	await expect(page.getByText('Filters · 3', { exact: true })).toBeVisible();
	await expect(tileValue(page, 'Sent')).toHaveText('0');
});

test('range chips work without JavaScript', async ({ browser, baseURL }) => {
	const context = await browser.newContext({ javaScriptEnabled: false, baseURL });
	const page = await context.newPage();
	await signIn(page, person);
	await page.goto('/?channel=email');
	await chip(page, '24h').click();
	await expect(page).toHaveURL(/\/\?range=24h&channel=email$/);
	await context.close();
});

test.describe('in Mexico City', () => {
	test.use({ timezoneId: 'America/Mexico_City' });

	test('custom range converts local inputs to ISO UTC and unpresses every chip', async ({
		page
	}) => {
		await page.goto('/?channel=email');
		await page.waitForLoadState('networkidle');
		await page.getByText('Custom range', { exact: true }).click();
		await page.getByLabel('From', { exact: true }).fill('2026-11-12T08:00');
		await page.getByLabel('To', { exact: true }).fill('2026-11-12T20:30');
		await page.getByRole('button', { name: 'Show range' }).click();

		await expect(page).toHaveURL(/from=/);
		const params = new URL(page.url()).searchParams;
		expect(params.get('from')).toBe('2026-11-12T14:00:00.000Z');
		expect(params.get('to')).toBe('2026-11-13T02:30:00.000Z');
		expect(params.get('channel')).toBe('email');
		expect(params.has('range')).toBe(false);
		await expect(
			page.getByRole('navigation', { name: 'Range' }).locator('[aria-current]')
		).toHaveCount(0);
	});

	test('a custom range ending before it starts is refused in words', async ({ page }) => {
		await page.goto('/');
		await page.waitForLoadState('networkidle');
		await page.getByText('Custom range', { exact: true }).click();
		await page.getByLabel('From', { exact: true }).fill('2026-11-12T20:00');
		await page.getByLabel('To', { exact: true }).fill('2026-11-12T08:00');
		await page.getByRole('button', { name: 'Show range' }).click();
		await expect(page.getByRole('alert')).toHaveText('From must be before To.');
		await expect(page).toHaveURL('/');
	});

	test('times and zone notes use the browser zone after hydration', async ({ page }) => {
		await page.goto('/');
		const usage = page.getByRole('region', { name: 'Provider usage' });
		const time = usage.getByTestId('utc-time').first();
		await expect(time).toHaveAttribute('datetime', /Z$/);
		await expect(time).toHaveText(COMPACT_TIME('CST'));
		await page.getByText('Custom range', { exact: true }).click();
		await expect(page.getByTestId('custom-range')).toContainText('Times in CST');
	});

	test('a refresh keeps the custom-range inputs in local time', async ({ page }) => {
		await page.clock.install();
		await page.goto('/?from=2026-11-12T14:00:00.000Z&to=2026-11-13T02:30:00.000Z');
		await page.waitForLoadState('networkidle');
		await page.getByText('Custom range', { exact: true }).click();
		await expect(page.getByLabel('From', { exact: true })).toHaveValue('2026-11-12T08:00');
		// An open disclosure holds the refresh, so close it and let the clock run.
		await page.getByText('Custom range', { exact: true }).click();
		const seen = dataRequests(page);
		await page.clock.runFor(30_000);
		await expect.poll(() => seen.length).toBe(1);
		await page.getByText('Custom range', { exact: true }).click();
		await expect(page.getByLabel('From', { exact: true })).toHaveValue('2026-11-12T08:00');
		await expect(page.getByLabel('To', { exact: true })).toHaveValue('2026-11-12T20:30');
	});
});

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });

	test('times and zone notes are rendered in UTC', async ({ page }) => {
		await page.goto('/');
		const usage = page.getByRole('region', { name: 'Provider usage' });
		await expect(usage.getByTestId('utc-time').first()).toHaveText(COMPACT_TIME('UTC'));
		await expect(page.getByTestId('zone-name').first()).toHaveText('UTC');
	});

	test('custom range submits the raw values, read as UTC', async ({ page }) => {
		await page.goto('/');
		await page.getByText('Custom range', { exact: true }).click();
		await page.getByLabel('From', { exact: true }).fill('2026-11-12T08:00');
		await page.getByLabel('To', { exact: true }).fill('2026-11-12T20:30');
		await page.getByRole('button', { name: 'Show range' }).click();
		await expect(page).toHaveURL(/from=2026-11-12T08%3A00/);
		await page.getByText('Custom range', { exact: true }).click();
		await expect(page.getByLabel('From', { exact: true })).toHaveValue('2026-11-12T08:00');
		await expect(page.getByLabel('To', { exact: true })).toHaveValue('2026-11-12T20:30');
	});

	test('the filters apply as a plain GET form', async ({ page }) => {
		await page.goto('/?range=3h');
		await page.getByText('Filters', { exact: true }).click();
		await filters(page).getByLabel('State').selectOption('bounced');
		await filters(page).getByRole('button', { name: 'Apply' }).click();
		await expect(page).toHaveURL(/range=3h/);
		await expect(page).toHaveURL(/state=bounced/);
		await expect(page.getByText('Filters · 1', { exact: true })).toBeVisible();
	});
});

test('provider usage shows the day and minute limits, the reset time and held messages', async ({
	page
}) => {
	await page.goto('/');
	const usage = page.getByRole('region', { name: 'Provider usage' });
	const email = usage.getByRole('listitem').filter({ hasText: 'Email' });
	await expect(email).toContainText('fake');
	await expect(email).toContainText(/\d+ \/ 1000 today/);
	await expect(email).toContainText(/\d+ \/ 60 this minute/);
	await expect(email.getByText(/^resets/)).toBeVisible();
	await expect(email.getByTestId('utc-time')).toHaveAttribute('datetime', /T00:00:00.000Z$/);
	const bar = email.getByRole('progressbar', { name: 'fake daily usage' });
	await expect(bar).toHaveAttribute('max', '1000');
	await expect(usage.getByRole('listitem').filter({ hasText: 'SMS' })).toContainText(
		/No provider · \d+ held/
	);
});

test('auto-refresh reloads the data every 30 s only while the tab is visible', async ({ page }) => {
	await page.clock.install();
	await page.goto('/');
	await page.waitForLoadState('networkidle');
	const seen = dataRequests(page);

	await page.clock.runFor(30_000);
	await expect.poll(() => seen.length).toBe(1);

	await page.evaluate(() => {
		Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => 'hidden' });
	});
	await page.clock.runFor(30_000);
	await page.waitForTimeout(500);
	expect(seen).toHaveLength(1);
	await page.evaluate(() => {
		Object.defineProperty(document, 'visibilityState', {
			configurable: true,
			get: () => 'visible'
		});
	});
	await page.clock.runFor(30_000);
	await expect.poll(() => seen.length).toBe(2);
});

test('an open filter disclosure keeps its choices and holds the refresh', async ({ page }) => {
	await page.clock.install();
	await page.goto('/');
	await page.waitForLoadState('networkidle');
	await page.getByText('Filters', { exact: true }).click();
	await filters(page).getByLabel('Message type').selectOption('sms');
	await filters(page).getByLabel('Sender').fill('alerts');
	const seen = dataRequests(page);
	await page.clock.runFor(30_000);
	await page.waitForTimeout(500);
	expect(seen).toEqual([]);
	await expect(filters(page).getByLabel('Message type')).toHaveValue('sms');
	await expect(filters(page).getByLabel('Sender')).toHaveValue('alerts');
});

test('Refresh reloads the data', async ({ page }) => {
	await page.goto('/');
	await page.waitForLoadState('networkidle');
	const seen = dataRequests(page);
	await page.getByRole('link', { name: 'Refresh' }).click();
	await expect.poll(() => seen.length).toBe(1);
	await expect(page).toHaveURL('/');
});

test('View messages carries the current filters', async ({ page }) => {
	await page.goto('/?range=7d&channel=email');
	await expect(page.getByRole('link', { name: 'View messages' })).toHaveAttribute(
		'href',
		'/messages?range=7d&channel=email'
	);
});

test('a range with no messages: zero tiles, an empty-chart sentence and no NaN', async ({
	page
}) => {
	await page.goto(`/?recipient=${tag()}`);
	for (const label of ['Delivered', 'Sent', 'Queued', 'Bounced', 'Failed', 'Retries']) {
		await expect(tileValue(page, label)).toHaveText('0');
	}
	await expect(page.getByText('No messages in this range')).toBeVisible();
	expect(await page.locator('body').innerText()).not.toContain('NaN');
});

test('a hostile filter is shown as text and does not widen the page', async ({ page }) => {
	let dialogs = 0;
	page.on('dialog', async (d) => {
		dialogs++;
		await d.dismiss();
	});
	await page.setViewportSize(viewport(390));
	await page.goto(`/?app=${encodeURIComponent('<script>alert(1)</script>')}`);
	await page.getByText('Filters · 1', { exact: true }).click();
	await expect(filters(page).getByLabel('Subscriber app')).toBeVisible();
	expect(dialogs).toBe(0);
	expect(await sideways(page)).toBe(0);
});

test('someone whose roles do not read messages is told so, with no Send probe', async ({
	browser,
	baseURL
}) => {
	const context = await browser.newContext({ baseURL });
	const page = await context.newPage();
	await signIn(page, member);
	await expect(page.getByText(`Signed in as ${member.username}`)).toBeVisible();
	await expect(page.getByText('Your roles do not include reading messages.')).toBeVisible();
	await expect(page.getByTestId('stat-tiles')).toHaveCount(0);
	await expect(page.getByRole('main').getByRole('link', { name: 'Send probe' })).toHaveCount(0);
	await context.close();
});

for (const theme of ['light', 'dark'] as const) {
	test.describe(`${theme} theme`, () => {
		test.use({ colorScheme: theme });

		test('the overview, its filters open, passes axe at every width', async ({ page }) => {
			const t = tag();
			await enqueue(recipients(t, 1));
			for (const width of WIDTHS) {
				await page.setViewportSize(viewport(width));
				await page.goto(`/?recipient=${t}`);
				await page.waitForLoadState('networkidle');
				await page.getByText('Filters · 1', { exact: true }).click();
				await page.getByText('Custom range', { exact: true }).click();
				expect
					.soft((await new AxeBuilder({ page }).analyze()).violations, `${width} px`)
					.toEqual([]);
				expect.soft(await sideways(page), `${width} px`).toBe(0);
			}
		});
	});
}

test('at 390 px the open filters keep the floor: 44 px targets, 12 px text, no sideways scroll', async ({
	page
}) => {
	await page.setViewportSize(viewport(390));
	await page.goto('/');
	await page.waitForLoadState('networkidle');
	await page.getByText('Filters', { exact: true }).click();
	await page.getByText('Custom range', { exact: true }).click();
	await page.evaluate(() => document.fonts.ready);
	expect(await floor(page, 'main')).toEqual({ small: [], tiny: [] });
	expect(await sideways(page)).toBe(0);
	await page.evaluate(() => (document.documentElement.style.fontSize = '200%'));
	expect(await sideways(page)).toBe(0);
});
