import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Locator, type Page } from '@playwright/test';
import {
	dayName,
	enqueue,
	floor,
	opener,
	openSheet,
	recipients,
	record,
	rows,
	sideways,
	tag
} from './commsgun';
import { test as throughEdge, type Edge } from './edge';
import { member, person, signIn } from './env';
import { viewport, WIDTHS } from './views';

// The overview (legacy e2e/overview.spec.ts) against the API this checkout builds. Every test's messages carry its own
// tag, and a recipient filter on it shows only them. A paused provider and failing endpoints are unit tests
// (src/routes/(app)/page.test.ts, src/lib/components/*.test.ts) or the kit's api-down project.

const DAY = 86_400_000;
const shows = (page: Page) => page.getByTestId('shows');

const tile = (page: Page, label: string) =>
	page.getByTestId('stat-tiles').locator('div', { has: page.getByText(label, { exact: true }) });
const tileValue = (page: Page, label: string) => tile(page, label).locator('dd').first();
const chip = (page: Page, range: string) =>
	page.getByRole('navigation', { name: 'Range' }).getByRole('link', { name: range, exact: true });
const filters = (page: Page) => page.getByTestId('filters');
const active = (page: Page) => page.getByRole('navigation', { name: 'Active filters' });
/** Each request for the page's data. A reload is two: the kit asks whether they come, then SvelteKit loads them. */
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
	await expect(page).toHaveTitle('Overview · commsgun');
	await expect(chip(page, '1h')).toHaveAttribute('aria-current', 'page');
	await expect(chip(page, '7d')).not.toHaveAttribute('aria-current');
	for (const [label, value] of [
		['Delivered', '0'],
		['Queued now', '0'],
		['Bounced', '0'],
		['Failed', '0'],
		['Retries', '0']
	]) {
		await expect(tileValue(page, label)).toHaveText(value);
	}
	await expect(
		page.getByText('Sent = accepted by the provider; Delivered = confirmed later')
	).toBeVisible();
	await expect(shows(page)).toHaveText(/^Last hour · updated \d{2}:\d{2}\s*$/);
	const apps = page.getByRole('region', { name: 'Messages by app' });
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
	await openSheet(page, 'Filters');
	await filters(page).getByLabel('Message type').selectOption('email');
	await filters(page).getByLabel('Subscriber app').selectOption('app');
	await filters(page).getByLabel('Recipient').fill(t);
	await filters(page).getByRole('button', { name: 'Apply' }).click();

	await expect(page).toHaveURL(new RegExp(`/\\?range=1h&channel=email&app=app&recipient=${t}$`));
	await expect(opener(page, 'Filters')).toHaveText('Filters · 3');
	await expect(filters(page)).toHaveCount(0);
	await expect(tileValue(page, 'Sent')).toHaveText('2');

	await openSheet(page, 'Filters');
	await filters(page).getByRole('link', { name: 'Clear' }).click();
	await expect(page).toHaveURL(/\/\?range=1h$/);
	await expect(opener(page, 'Filters')).toHaveText('Filters');
	await expect(active(page)).toHaveCount(0);

	await page.goBack();
	await expect(page).toHaveURL(new RegExp(`channel=email&app=app&recipient=${t}$`));
	await expect(opener(page, 'Filters')).toHaveText('Filters · 3');
});

test('each active filter is named on the page, and its chip removes only that one', async ({
	page
}) => {
	await page.goto('/?range=7d&channel=email&state=failed&app=app&error_type=provider_rejected');
	const chips = active(page).getByRole('link');
	await expect(chips).toHaveText([
		/^\s*Email ×/,
		/^\s*Failed ×/,
		/^\s*app ×/,
		/^\s*Refused by the provider ×/,
		/^\s*Clear\s*$/
	]);
	await active(page).getByRole('link', { name: /remove the subscriber app filter/ }).click();
	await expect(page).toHaveURL('/?range=7d&channel=email&state=failed&error_type=provider_rejected');
	await expect(chips).toHaveCount(4);
	await active(page).getByRole('link', { name: 'Clear', exact: true }).click();
	await expect(page).toHaveURL('/?range=7d');
	await expect(active(page)).toHaveCount(0);
});

test('an app leads to exactly the messages its number counts', async ({ page }) => {
	const t = tag();
	const now = Date.now();
	const iso = (ms: number) => new Date(ms).toISOString();
	// The first of the 31 days of UTC that the API counts for 30 days and some minutes; the sweep takes older ones.
	const first = Math.min(now - 30 * DAY + 300_000, (Math.floor(now / DAY) - 29) * DAY - 1000);
	record({ recipient: `${t}-first@example.test`, state: 'delivered', createdAt: first });
	record({ recipient: `${t}-old@example.test`, state: 'delivered', createdAt: now - 3 * DAY });
	await enqueue(recipients(t, 2));
	const to = iso(now + 60_000);
	for (const [range, count] of [
		['range=24h', 2],
		[`from=${iso(now - 30 * DAY - 600_000)}&to=${to}`, 4],
		[`from=${iso(now - 90 * DAY)}&to=${to}`, 4]
	] as const) {
		await page.goto(`/?${range}&recipient=${t}`);
		const app = page.getByRole('region', { name: 'Messages by app' }).getByRole('link');
		await expect(app, range).toHaveText(new RegExp(`app\\s*${count}`));
		await app.click();
		await expect(page.getByRole('heading', { level: 1, name: 'Messages' })).toBeVisible();
		await expect(rows(page), range).toHaveCount(count);
	}
});

test('state, error type and sender land in the URL and narrow what the API counts', async ({
	page
}) => {
	const t = tag();
	await enqueue(recipients(t, 1));
	await sentShows(page, `/?recipient=${t}`, 1);
	await openSheet(page, 'Filters');
	await filters(page).getByLabel('Sender').fill('nobody@');
	await filters(page).getByRole('button', { name: 'Apply' }).click();
	await expect(page).toHaveURL(new RegExp(`/\\?range=1h&sender=nobody%40&recipient=${t}$`));
	await expect(tileValue(page, 'Sent')).toHaveText('0');

	await page.goto(`/?state=bounced&error_type=timeout&recipient=${t}`);
	await expect(opener(page, 'Filters')).toHaveText('Filters · 3');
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

	test('custom range converts local inputs to ISO UTC, and the page says which range it shows', async ({
		page
	}) => {
		await page.goto('/?channel=email');
		await openSheet(page, 'Custom range');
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
		await expect(opener(page, 'Custom range')).toHaveAttribute('aria-current', 'true');
		await expect(shows(page)).toContainText(/^12 Nov( 2026)?, 08:00 to 20:30 · updated/);
	});

	test('a custom range that cannot be shown is refused on its field, and the sheet stays', async ({
		page
	}) => {
		await page.goto('/');
		const sheet = await openSheet(page, 'Custom range');
		const from = sheet.getByLabel('From', { exact: true });
		const to = sheet.getByLabel('To', { exact: true });
		const show = sheet.getByRole('button', { name: 'Show range' });
		const refused = async (field: typeof from, other: typeof from, text: string) => {
			await expect(field).toHaveAccessibleDescription(text);
			await expect(field).toHaveAttribute('aria-invalid', 'true');
			await expect(field).toBeFocused();
			await expect(other).not.toHaveAttribute('aria-invalid', 'true');
			await expect(page).toHaveURL('/');
		};
		await show.click();
		await expect(sheet.getByText('Enter a date and time')).toHaveCount(2);
		await expect(from).toBeFocused();
		await from.fill('2026-11-12T20:00');
		await show.click();
		await refused(to, from, 'Enter a date and time');
		await to.fill('2026-11-12T08:00');
		await show.click();
		await refused(to, from, 'From must be before To.');
		await from.fill('2026-10-10T08:00');
		await show.click();
		await refused(from, to, 'Choose 30 days or less. Messages are kept for 30 days.');
	});

	test('times and the zone\'s name use the browser zone after hydration', async ({ page }) => {
		await page.goto('/');
		const usage = page.getByRole('region', { name: 'Provider usage' });
		const time = usage.getByTestId('utc-time').first();
		await expect(time).toHaveAttribute('datetime', /T00:00:00.000Z$/);
		// Midnight UTC is 18:00 here: today, or tomorrow once it has passed.
		await expect(time).toHaveText(/^(\d+ \w{3}, )?18:00$/);
		const sheet = await openSheet(page, 'Custom range');
		await expect(sheet).toContainText('Times in Central Standard Time');
	});

	test('a refresh keeps the custom-range inputs in local time', async ({ page }) => {
		await page.clock.install();
		await page.goto('/?from=2026-11-12T14:00:00.000Z&to=2026-11-13T02:30:00.000Z');
		await page.waitForLoadState('networkidle');
		const sheet = await openSheet(page, 'Custom range');
		await expect(page.getByLabel('From', { exact: true })).toHaveValue('2026-11-12T08:00');
		// An open sheet holds the refresh, so close it and let the clock run.
		await page.keyboard.press('Escape');
		await expect(sheet).toBeHidden();
		const seen = dataRequests(page);
		await page.clock.runFor(30_000);
		await expect.poll(() => seen.length).toBe(2);
		await openSheet(page, 'Custom range');
		await expect(page.getByLabel('From', { exact: true })).toHaveValue('2026-11-12T08:00');
		await expect(page.getByLabel('To', { exact: true })).toHaveValue('2026-11-12T20:30');
	});
});

test.describe('before the script has run', () => {
	test.use({ timezoneId: 'America/Mexico_City' });

	/** The overview in a browser without its scripts yet, and what lets them arrive. */
	async function early(page: Page, edge: Edge) {
		const script = edge.hold('GET /_app/immutable/entry/');
		const storageState = await page.context().storageState();
		const context = await page.context().browser()!.newContext({ storageState });
		const fresh = await context.newPage();
		await fresh.goto('/?range=24h', { waitUntil: 'commit' });
		await expect.poll(() => script.asked).toBeGreaterThan(0);
		return { page: fresh, release: script.release, close: () => context.close() };
	}

	throughEdge('the choices and the text of an open form go on in its sheet', async ({ page, edge }) => {
		const { page: fresh, release, close } = await early(page, edge);
		await fresh.getByText('Filters', { exact: true }).click();
		await filters(fresh).getByLabel('Message type').selectOption('email');
		await filters(fresh).getByLabel('Sender').fill('alerts');
		release();
		const sheet = fresh.getByRole('dialog', { name: 'Filters' });
		await expect(sheet).toBeVisible();
		await expect(sheet.getByLabel('Message type')).toHaveValue('email');
		await expect(sheet.getByLabel('Sender')).toHaveValue('alerts');
		await sheet.getByRole('button', { name: 'Apply' }).click();
		await expect(fresh).toHaveURL('/?range=24h&channel=email&sender=alerts');
		await close();
	});

	throughEdge('a time typed as UTC stays that time, in the browser zone', async ({ page, edge }) => {
		const { page: fresh, release, close } = await early(page, edge);
		await fresh.getByText('Custom range', { exact: true }).click();
		await expect(fresh.getByText('Times in UTC')).toBeVisible();
		await fresh.getByLabel('From', { exact: true }).fill('2026-11-12T14:00');
		release();
		const sheet = fresh.getByRole('dialog', { name: 'Custom range' });
		await expect(sheet).toContainText('Times in Central Standard Time');
		await expect(sheet.getByLabel('From', { exact: true })).toHaveValue('2026-11-12T08:00');
		await expect(sheet.getByLabel('To', { exact: true })).toHaveValue('');
		await close();
	});
});

test.describe('in Madrid, the night the clocks go forward', () => {
	test.use({ timezoneId: 'Europe/Madrid' });

	test('a custom range over the missing hour keeps what was typed', async ({ page }) => {
		await page.goto('/');
		await openSheet(page, 'Custom range');
		await page.getByLabel('From', { exact: true }).fill('2026-03-29T01:30');
		await page.getByLabel('To', { exact: true }).fill('2026-03-29T03:30');
		await page.getByRole('button', { name: 'Show range' }).click();
		await expect(page).toHaveURL(/from=/);
		const params = new URL(page.url()).searchParams;
		// Two hours on the clock, one hour of time.
		expect(params.get('from')).toBe('2026-03-29T00:30:00.000Z');
		expect(params.get('to')).toBe('2026-03-29T01:30:00.000Z');
		await expect(shows(page)).toContainText(/^29 Mar( 2026)?, 01:30 to 03:30/);
		await openSheet(page, 'Custom range');
		await expect(page.getByLabel('From', { exact: true })).toHaveValue('2026-03-29T01:30');
		await expect(page.getByLabel('To', { exact: true })).toHaveValue('2026-03-29T03:30');
	});
});

for (const timezoneId of ['America/New_York', 'Asia/Tokyo']) {
	test.describe(`in ${timezoneId}`, () => {
		test.use({ timezoneId });

		test('the bars of 30 days are days of UTC, in the chart and in its table', async ({ page }) => {
			const t = tag();
			const today = Math.floor(Date.now() / DAY) * DAY;
			record({ recipient: `${t}@example.test`, state: 'failed', createdAt: today - 5 * DAY });
			await page.goto(`/?range=30d&recipient=${t}`);
			await page.waitForLoadState('networkidle');
			const chart = page.getByRole('region', { name: 'Outcomes' });
			await expect(chart).toContainText('Messages per day, days in UTC');
			await chart.getByText('Chart data').click();
			await expect(chart.getByRole('row').last()).toHaveText(
				new RegExp(`^\\s*${dayName(today - 5 * DAY)}\\s*1 failed\\s*$`)
			);
			await expect(chart.getByTestId('outcome-chart')).toContainText(dayName(Date.now()));
		});
	});
}

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });

	test('times and zone notes are rendered in UTC', async ({ page }) => {
		await page.goto('/');
		const usage = page.getByRole('region', { name: 'Provider usage' });
		await expect(usage.getByTestId('utc-time').first()).toHaveText(
			`${dayName(Date.now() + DAY)}, 00:00`
		);
		await expect(page.getByTestId('zone-name').first()).toHaveText('UTC');
	});

	test('custom range submits the raw values, read as UTC', async ({ page }) => {
		await page.goto('/');
		await page.getByText('Custom range', { exact: true }).click();
		await page.getByLabel('From', { exact: true }).fill('2026-11-12T08:00');
		await page.getByLabel('To', { exact: true }).fill('2026-11-12T20:30');
		await page.getByRole('button', { name: 'Show range' }).click();
		await expect(page).toHaveURL(/from=2026-11-12T08%3A00/);
		await expect(shows(page)).toContainText(/^12 Nov( 2026)?, 08:00 to 20:30/);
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
		await expect(active(page).getByRole('link', { name: /^Bounced/ })).toBeVisible();
	});

	test('an open form takes a row of its own and does not widen the page', async ({ page }) => {
		for (const width of [360, 768, 1280]) {
			await page.setViewportSize({ width, height: 800 });
			await page.goto('/');
			const custom = page.locator('details', { hasText: 'Custom range' });
			await page.getByText('Filters', { exact: true }).click();
			const form = (await filters(page).boundingBox())!;
			const other = (await custom.boundingBox())!;
			expect(other.y, `${width} px`).toBeGreaterThan(form.y + form.height);
			expect(await sideways(page), `${width} px`).toBe(0);
		}
	});
});

test('provider usage shows the day and minute limits, the reset time and held messages', async ({
	page
}) => {
	await page.goto('/');
	const usage = page.getByRole('region', { name: 'Provider usage' });
	const email = usage.getByRole('listitem').filter({ hasText: 'Email' });
	await expect(email).toContainText('Fake');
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
	await expect.poll(() => seen.length).toBe(2);

	await page.evaluate(() => {
		Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => 'hidden' });
	});
	await page.clock.runFor(30_000);
	await page.waitForTimeout(500);
	expect(seen).toHaveLength(2);
	await page.evaluate(() => {
		Object.defineProperty(document, 'visibilityState', {
			configurable: true,
			get: () => 'visible'
		});
	});
	await page.clock.runFor(30_000);
	await expect.poll(() => seen.length).toBe(4);
});

test('a reload brings the new numbers, and leaves the focus and the scroll position', async ({
	page
}) => {
	const recipient = `${tag()}@example.test`;
	const fail = () => record({ recipient, state: 'failed', createdAt: Date.now() - 60_000 });
	fail();
	await page.clock.install();
	await page.setViewportSize(viewport(390));
	await page.goto(`/?range=7d&recipient=${recipient}`);
	await page.waitForLoadState('networkidle');
	const link = page.getByRole('link', { name: 'View messages' });
	await link.focus();
	await page.evaluate(() => scrollBy(0, 100));
	const at = await page.evaluate(() => scrollY);
	expect(at).toBeGreaterThan(0);
	fail();
	await page.clock.runFor(30_000);
	await expect(tileValue(page, 'Failed')).toHaveText('2');
	await expect(link).toBeFocused();
	expect(await page.evaluate(() => scrollY)).toBe(at);
});

test('an open filter sheet keeps its choices and holds the refresh', async ({ page }) => {
	await page.clock.install();
	await page.goto('/');
	await page.waitForLoadState('networkidle');
	await openSheet(page, 'Filters');
	await filters(page).getByLabel('Message type').selectOption('sms');
	await filters(page).getByLabel('Sender').fill('alerts');
	const seen = dataRequests(page);
	await page.clock.runFor(30_000);
	await page.waitForTimeout(500);
	expect(seen).toEqual([]);
	await expect(filters(page).getByLabel('Message type')).toHaveValue('sms');
	await expect(filters(page).getByLabel('Sender')).toHaveValue('alerts');
});

// The request that tries the connection and the session before a reload.
const CHECK = 'HEAD /account';

throughEdge('Refresh reloads the data, and is busy until the answer is here', async ({
	page,
	edge
}) => {
	await page.goto('/');
	await page.waitForLoadState('networkidle');
	const seen = dataRequests(page);
	const check = edge.hold(CHECK);
	const refresh = page.getByRole('link', { name: 'Refresh' });
	await refresh.click();
	await expect(refresh).toHaveAttribute('aria-busy', 'true');
	await refresh.dispatchEvent('click');
	await expect.poll(() => check.asked).toBe(1);
	expect(seen).toEqual([]);
	check.release();
	await expect.poll(() => seen.length).toBe(2);
	await expect(refresh).toHaveAttribute('aria-busy', 'false');
	expect(check.asked).toBe(1);
	await expect(page).toHaveURL('/');
});

throughEdge('a sheet that opens while a refresh waits for its answer stays open', async ({
	page,
	edge
}) => {
	await page.goto('/');
	await page.waitForLoadState('networkidle');
	const seen = dataRequests(page);
	const check = edge.hold(CHECK);
	const refresh = page.getByRole('link', { name: 'Refresh' });
	await refresh.click();
	await openSheet(page, 'Filters');
	await filters(page).getByLabel('Sender').fill('alerts');
	const answered = page.waitForResponse((r) => r.request().method() === 'HEAD');
	check.release();
	await answered;
	await expect(refresh).toHaveAttribute('aria-busy', 'false');
	await expect(filters(page).getByLabel('Sender')).toHaveValue('alerts');
	expect(seen).toEqual([]);
});

for (const [part, holds] of [
	['asks for its data', () => true],
	['loads its data', (url: URL) => url.searchParams.has('x-sveltekit-invalidated')]
] as const) {
	test(`Send probe opens its form at once while the overview ${part}`, async ({ page }) => {
		const recipient = `${tag()}@example.test`;
		await page.goto(`/?recipient=${recipient}`);
		await page.waitForLoadState('networkidle');
		let release = () => {};
		const held = new Promise<void>((done) => (release = done));
		let waiting = 0;
		await page.route(
			(url) => url.pathname === '/__data.json' && holds(url),
			async (route) => {
				waiting++;
				await held;
				// The page may have given the request up.
				await route.continue().catch(() => {});
			}
		);
		await page.getByRole('link', { name: 'Refresh' }).click();
		await expect.poll(() => waiting).toBe(1);
		await page.getByRole('main').getByRole('link', { name: 'Send probe' }).click();
		const sheet = page.getByRole('dialog', { name: 'Send probe' });
		await expect(sheet).toBeVisible({ timeout: 2000 });
		record({ recipient, state: 'failed', createdAt: Date.now() - 60_000 });
		release();
		await page.keyboard.press('Escape');
		await expect(sheet).toBeHidden();
		// The reload that the sheet held up is made up for.
		await expect(tileValue(page, 'Failed')).toHaveText('1');
	});
}

test('a reload after the session has ended leads to sign-in', async ({ page, context }) => {
	await page.goto('/?range=7d');
	await page.waitForLoadState('networkidle');
	await context.clearCookies();
	await page.getByRole('link', { name: 'Refresh' }).click();
	await expect(page).toHaveURL(`/login?next=${encodeURIComponent('/?range=7d')}`);
});

test('without a connection the numbers stay, and the page says how old they are', async ({
	page,
	context
}) => {
	const t = tag();
	await enqueue(recipients(t, 2));
	await page.clock.install();
	await sentShows(page, `/?recipient=${t}`, 2);
	await page.waitForLoadState('networkidle');
	const before = await shows(page).innerText();
	const trouble = shows(page).getByRole('status');

	await context.setOffline(true);
	await page.clock.runFor(30_000);
	await expect(trouble).toHaveText('No connection.');
	await expect(shows(page)).toContainText(before.trim());
	await expect(tileValue(page, 'Sent')).toHaveText('2');
	await page.getByRole('link', { name: 'Refresh' }).click();
	await expect(trouble).toHaveText('No connection.');
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('Overview');

	// The next tick tries again by itself.
	await context.setOffline(false);
	await page.clock.runFor(30_000);
	await expect(trouble).toHaveText('');
	await expect(tileValue(page, 'Sent')).toHaveText('2');
});

throughEdge('a server that does not respond leaves the numbers too', async ({ page, edge }) => {
	await page.goto('/');
	await page.waitForLoadState('networkidle');
	const seen = dataRequests(page);
	edge.refuse(CHECK, 503);
	await page.getByRole('link', { name: 'Refresh' }).click();
	await expect(shows(page).getByRole('status')).toHaveText('The server is not responding.');
	await expect(page.getByTestId('stat-tiles')).toBeVisible();
	expect(seen).toEqual([]);
});

test('View messages carries the current filters', async ({ page }) => {
	await page.goto('/?range=7d&channel=email');
	await expect(page.getByRole('link', { name: 'View messages' })).toHaveAttribute(
		'href',
		'/messages?range=7d&channel=email'
	);
});

// A scroll that begins on a link touches it: an answer fetched then would still be shown hours later.
test('a link that was only touched before opens with what is true now', async ({ page }) => {
	const t = tag();
	const fail = () =>
		record({
			recipient: `${t}@example.test`,
			state: 'failed',
			createdAt: Date.now() - 60_000,
			errorType: 'timeout'
		});
	fail();
	await page.goto(`/?recipient=${t}`);
	await page.waitForLoadState('networkidle');
	const link = page.getByRole('link', { name: 'View messages' });
	const early = page
		.waitForResponse((r) => r.url().includes('/messages/__data.json'), { timeout: 1000 })
		.catch(() => null);
	await link.dispatchEvent('touchstart');
	await early;
	fail();
	await link.click();
	await expect(page.getByRole('heading', { level: 1, name: 'Messages' })).toBeVisible();
	await expect(rows(page)).toHaveCount(2);
});

test('a range with no messages: zero tiles, an empty-chart sentence and no NaN', async ({
	page
}) => {
	await page.goto(`/?recipient=${tag()}`);
	for (const label of ['Delivered', 'Sent', 'Queued now', 'Bounced', 'Failed', 'Retries']) {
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
	await expect(active(page).getByRole('link').first()).toContainText('<script>alert(1)</script>');
	await openSheet(page, 'Filters');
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
	await expect(
		page.getByText(
			'Your account can sign in but cannot read messages. Ask an administrator for access.'
		)
	).toBeVisible();
	await expect(page.getByRole('navigation', { name: 'Range' })).toHaveCount(0);
	await expect(page.getByTestId('stat-tiles')).toHaveCount(0);
	await expect(page.getByRole('main').getByRole('link', { name: 'Send probe' })).toHaveCount(0);
	await context.close();
});

test('the title stands on the content grid, and the controls leave the numbers on the first screen', async ({
	page
}) => {
	for (const width of WIDTHS) {
		await page.setViewportSize(viewport(width));
		await page.goto('/?state=failed&recipient=nobody');
		await page.evaluate(() => document.fonts.ready);
		const box = async (l: ReturnType<Page['locator']>) => (await l.boundingBox())!;
		const title = await box(page.getByRole('heading', { level: 1 }));
		const tiles = await box(page.getByTestId('stat-tiles'));
		const probe = await box(page.getByRole('main').getByRole('link', { name: 'Send probe' }));
		expect(title.x, `${width} px`).toBeCloseTo(tiles.x, 0);
		expect(tiles.y, `${width} px`).toBeLessThan(width < 768 ? 350 : 400);
		if (width >= 1280) {
			const usage = await box(page.getByRole('region', { name: 'Provider usage' }));
			expect(probe.x + probe.width, `${width} px`).toBeCloseTo(usage.x + usage.width, 0);
		} else {
			// Filters and Custom range share a row of their own and fill it.
			const custom = await box(opener(page, 'Custom range'));
			expect(custom.x + custom.width, `${width} px`).toBeCloseTo(tiles.x + tiles.width, 0);
			expect(custom.y, `${width} px`).toBe((await box(opener(page, 'Filters'))).y);
		}
		expect(await sideways(page), `${width} px`).toBe(0);
	}
});

test('on a phone the row of ranges starts with the current one in view', async ({ page }) => {
	await page.setViewportSize({ width: 360, height: 740 });
	await page.goto('/?range=30d');
	await expect(chip(page, '30d')).toBeInViewport({ ratio: 1 });
	await expect(chip(page, '1h')).not.toBeInViewport();
	await page.goto('/?range=1h');
	await expect(chip(page, '1h')).toBeInViewport({ ratio: 1 });
});

for (const theme of ['light', 'dark'] as const) {
	test.describe(`${theme} theme`, () => {
		test.use({ colorScheme: theme });

		test('the overview and its two sheets pass axe at every width', async ({ page }) => {
			const t = tag();
			await enqueue(recipients(t, 1));
			record({ recipient: `${t}@example.test`, state: 'failed', createdAt: Date.now() - 60_000 });
			const check = async (what: string) => {
				expect.soft((await new AxeBuilder({ page }).analyze()).violations, what).toEqual([]);
				expect.soft(await sideways(page), what).toBe(0);
			};
			for (const width of WIDTHS) {
				await page.setViewportSize(viewport(width));
				await page.goto(`/?recipient=${t}&state=failed`);
				await page.waitForLoadState('networkidle');
				await page.getByText('Chart data').click();
				await check(`${width} px`);
				await openSheet(page, 'Filters');
				await check(`Filters at ${width} px`);
				await page.keyboard.press('Escape');
				await expect(page.getByRole('dialog')).toHaveCount(0);
				const sheet = await openSheet(page, 'Custom range');
				await sheet.getByRole('button', { name: 'Show range' }).click();
				await check(`Custom range at ${width} px`);
			}
		});
	});
}

test('at 390 px the overview and its sheets keep the floor: 44 px targets, 12 px text, no sideways scroll', async ({
	page
}) => {
	const t = tag();
	record({ recipient: `${t}@example.test`, state: 'failed', createdAt: Date.now() - 60_000 });
	await page.setViewportSize(viewport(390));
	await page.goto(`/?recipient=${t}`);
	await page.evaluate(() => document.fonts.ready);
	expect(await floor(page, 'main')).toEqual({ small: [], tiny: [] });
	for (const name of ['Filters', 'Custom range'] as const) {
		await openSheet(page, name);
		expect(await floor(page, '[role="dialog"]'), name).toEqual({ small: [], tiny: [] });
		expect(await sideways(page), name).toBe(0);
		await page.keyboard.press('Escape');
		await expect(page.getByRole('dialog')).toHaveCount(0);
	}
	await page.evaluate(() => (document.documentElement.style.fontSize = '200%'));
	expect(await sideways(page)).toBe(0);
});

test('at 360 px and 200 % text the days under the chart stay in its card', async ({ page }) => {
	const t = tag();
	record({ recipient: `${t}@example.test`, state: 'failed', createdAt: Date.now() - 60_000 });
	await page.setViewportSize({ width: 360, height: 740 });
	await page.goto(`/?range=24h&recipient=${t}`);
	await page.evaluate(() => document.fonts.ready);
	const chart = page.getByTestId('outcome-chart');
	const days = chart.locator('[aria-hidden="true"] span', { hasText: /\d{2}:\d{2}$/ });
	const [first, middle, last] = [days.nth(0), days.nth(1), days.nth(2)];
	// In the last hour of a UTC day the 24 hours start at this day's 00:00.
	await expect(first).toHaveText(/^(Yesterday|Today) /);
	await expect(middle).toBeVisible();
	await page.evaluate(() => (document.documentElement.style.fontSize = '200%'));
	const right = async (of: Locator) => {
		const box = (await of.boundingBox())!;
		return box.x + box.width;
	};
	expect(await right(last)).toBeLessThanOrEqual(await right(chart));
	expect(await sideways(page)).toBe(0);
	await expect(first).toBeVisible();
	await expect(middle).toBeHidden();
});
