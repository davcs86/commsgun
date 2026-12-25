import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Locator, type Page } from '@playwright/test';
import {
	appSender,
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
import { person, signIn } from './env';
import { viewport, WIDTHS } from './views';

// The message list and detail (legacy e2e/messages.spec.ts) against the API this checkout builds; each test's messages
// carry its own tag. Held and hostile messages are unit tests (src/routes/(app)/messages/page.test.ts).

const DAY = 86_400_000;
const PAGE_SIZE = 50;
const LONG = 'alexandra.montgomery-fitzgerald+notifications@mail.longdomainexample.co.uk';
const states = (page: Page) => page.getByRole('navigation', { name: 'State' });
/** The day headings of the list, in order. */
const days = (page: Page) =>
	page.getByRole('rowheader').or(page.getByRole('main').getByRole('heading', { level: 2 }));

/** The ids of the messages in the list. */
const idsOf = (page: Page) =>
	rows(page)
		.getByRole('link')
		.evaluateAll((as) =>
			as.map((a) => new URL((a as HTMLAnchorElement).href).pathname.split('/')[2])
		);

/** Waits until the worker has sent every message of the list at path. */
async function allSent(page: Page, path: string, n: number) {
	await expect(async () => {
		await page.goto(path);
		await expect(rows(page).filter({ hasText: 'Sent' })).toHaveCount(n, { timeout: 1000 });
	}).toPass({ timeout: 20_000 });
}

test.beforeEach(async ({ page }) => {
	await signIn(page, person);
});

test('on a phone each message is a card with state, channel, time, recipient, app and error', async ({
	page
}) => {
	const t = tag();
	const createdAt = Date.now() - 60_000;
	record({
		recipient: `${t}@example.test`,
		state: 'failed',
		createdAt,
		errorType: 'timeout',
		attempts: ['timeout']
	});
	await page.setViewportSize(viewport(390));
	await page.goto(`/messages?recipient=${t}`);
	await expect(page.getByRole('heading', { level: 1, name: 'Messages' })).toBeVisible();
	await expect(page).toHaveTitle('Messages · commsgun');
	await expect(page.getByText('Created in the last hour', { exact: true })).toBeVisible();
	await expect(page.getByRole('table')).toHaveCount(0);
	const row = rows(page).first();
	await expect(row.getByTestId('state-badge')).toHaveText('Failed');
	await expect(row).toContainText('Email');
	await expect(row).toContainText(`${t}@example.test`);
	await expect(row).toContainText('app · Timed out');
	await expect(row.locator('time')).toHaveAttribute('datetime', new Date(createdAt).toISOString());
	expect(await sideways(page)).toBe(0);
});

test('from 768 px the list is a table, and no address makes it scroll sideways', async ({
	page
}) => {
	const t = tag();
	for (const [i, errorType] of ['timeout', 'provider_rejected'].entries())
		record({
			recipient: `${t}.${LONG}`,
			state: 'failed',
			createdAt: Date.now() - (i + 1) * 60_000,
			errorType,
			attempts: [errorType]
		});
	for (const [width, columns] of [
		[768, ['Time', 'State', 'Recipient']],
		[1024, ['Time', 'State', 'Recipient']],
		[1280, ['Time', 'State', 'Recipient', 'App', 'Attempts', 'Error']]
	] as const) {
		await page.setViewportSize({ width, height: 800 });
		await page.goto(`/messages?recipient=${t}`);
		const table = page.getByRole('region', { name: 'Messages' });
		await expect(table.getByRole('columnheader')).toHaveText([...columns]);
		await expect(rows(page)).toHaveCount(2);
		await expect(rows(page).first()).toContainText('Failed');
		await expect(rows(page).first()).toContainText('Timed out');
		expect(await sideways(page), `${width} px`).toBe(0);
		expect(
			await table.evaluate((el) => el.scrollWidth - el.clientWidth),
			`the table at ${width} px`
		).toBe(0);
	}
});

test('a long recipient and an error take two lines each, with the channel on the last one', async ({
	page
}) => {
	record({
		app: 'trackstand-notices',
		recipient: LONG,
		state: 'failed',
		createdAt: Date.now() - 60_000,
		errorType: 'provider_rejected',
		attempts: ['provider_rejected']
	});
	/** Where the lines of text in it begin, from the top of the page. */
	const lines = (text: Locator) =>
		text.evaluate((el) => {
			const tops = new Set<number>();
			const texts = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
			while (texts.nextNode()) {
				const range = document.createRange();
				range.selectNodeContents(texts.currentNode);
				for (const box of range.getClientRects()) if (box.width > 0) tops.add(Math.round(box.top));
			}
			return [...tops].sort((a, b) => a - b);
		});
	for (const width of [1280, 1920]) {
		await page.setViewportSize({ width, height: 800 });
		await page.goto(`/messages?recipient=${encodeURIComponent(LONG)}`);
		// The other tests' recipients end like this one.
		const row = rows(page)
			.filter({ hasText: /Failed\s+alexandra/ })
			.first();
		const error = row.getByRole('cell', { name: 'Refused by the provider', exact: true });
		expect((await lines(error)).length, `the error at ${width} px`).toBeLessThanOrEqual(2);
		const recipient = await lines(row.getByRole('cell', { name: LONG }));
		expect(recipient, `the recipient at ${width} px`).toHaveLength(2);
		expect(await lines(row.getByText('· Email'))).toEqual(recipient.slice(1));
	}
});

test('the state has a row of its own, that Filters does not count and Clear leaves alone', async ({
	page
}) => {
	record({ recipient: `${tag()}@example.test`, state: 'failed', createdAt: Date.now() - 60_000 });
	await page.goto('/messages?range=7d&app=app');
	await expect(states(page).getByRole('link', { name: 'Any state' })).toHaveAttribute(
		'aria-current',
		'page'
	);
	await states(page).getByRole('link', { name: 'Failed' }).click();
	await expect(page).toHaveURL('/messages?range=7d&state=failed&app=app');
	await expect(opener(page, 'Filters')).toHaveText('Filters · 1');
	const sheet = await openSheet(page, 'Filters');
	await expect(sheet.getByLabel('State')).toHaveCount(0);
	await sheet.getByLabel('Sender').fill('nobody');
	await sheet.getByRole('button', { name: 'Apply' }).click();
	await expect(page).toHaveURL('/messages?range=7d&state=failed&app=app&sender=nobody');
	await expect(sheet).toBeHidden();
	await page.getByRole('link', { name: 'Clear', exact: true }).click();
	await expect(page).toHaveURL('/messages?range=7d&state=failed');
	await expect(states(page).getByRole('link', { name: 'Failed' })).toHaveAttribute(
		'aria-current',
		'page'
	);
});

test('Apply keeps an app and an error type of the address that no message has', async ({ page }) => {
	const app = `gone-${tag()}`;
	await page.goto(`/messages?range=7d&app=${app}&error_type=gone`);
	const sheet = await openSheet(page, 'Filters');
	await expect(sheet.getByLabel('Subscriber app')).toHaveValue(app);
	await expect(sheet.getByLabel('Error type')).toHaveValue('gone');
	await sheet.getByLabel('Sender').fill('nobody');
	await sheet.getByRole('button', { name: 'Apply' }).click();
	await expect(page).toHaveURL(`/messages?range=7d&app=${app}&error_type=gone&sender=nobody`);
});

// Two messages of one UTC day three hours apart: midnight in New York is between the first two, in Tokyo the others.
for (const [timezoneId, zone, hours, split] of [
	['America/New_York', 'Eastern Time', [3, 6], true],
	['Asia/Tokyo', 'Japan Standard Time', [3, 6], false],
	['Asia/Tokyo', 'Japan Standard Time', [14, 16], true]
] as const) {
	test.describe(`in ${timezoneId}`, () => {
		test.use({ timezoneId });

		test(`messages of ${hours.join(' and ')} h UTC are under ${split ? 'two days' : 'one day'}`, async ({
			page
		}) => {
			const t = tag();
			const day = Math.floor(Date.now() / DAY) * DAY - 5 * DAY;
			for (const h of hours)
				record({
					recipient: `${t}-${h}@example.test`,
					state: 'delivered',
					createdAt: day + h * 3_600_000
				});
			const east = timezoneId === 'Asia/Tokyo';
			const seen = split ? (east ? [day + DAY, day] : [day, day - DAY]) : [day];
			const names = seen.map((ms) => dayName(ms, timezoneId));
			for (const width of [390, 1280] as const) {
				await page.setViewportSize(viewport(width));
				await page.goto(`/messages?range=7d&recipient=${t}`);
				await expect(days(page).filter({ visible: true })).toHaveText(names);
				await expect(page.getByText('Times are in')).toHaveText(`Times are in ${zone}`);
			}
		});
	});
}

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
	await expect(opener(page, 'Filters')).toHaveText('Filters · 3');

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
	const first = await idsOf(page);
	await expect(page.getByRole('link', { name: 'Newest' })).toHaveCount(0);
	await page.getByRole('link', { name: 'Older' }).click();
	await expect(page).toHaveURL(new RegExp(`/messages\\?range=1h&recipient=${t}&cursor=`));
	await expect(rows(page)).toHaveCount(1);
	// The one message the first page left out.
	const [rest] = await idsOf(page);
	expect(ids).toContain(rest);
	expect(first).not.toContain(rest);
	await expect(page.getByRole('link', { name: 'Older' })).toHaveCount(0);
	await page.getByRole('link', { name: 'Newest' }).click();
	await expect(page).toHaveURL(new RegExp(`/messages\\?range=1h&recipient=${t}$`));
	await expect(rows(page)).toHaveCount(PAGE_SIZE);
});

test('a page the API refuses leads to the newest one, not to a 500', async ({ page }) => {
	const response = await page.goto('/messages?range=7d&cursor=garbage');
	expect(response?.status()).toBe(200);
	await expect(page.getByRole('alert')).toContainText('Couldn’t load the messages.');
	await page.getByRole('link', { name: 'Newest' }).first().click();
	await expect(page).toHaveURL('/messages?range=7d');
	await expect(page.getByRole('alert')).toHaveCount(0);
});

test('no match: an empty state and no Older', async ({ page }) => {
	await page.goto(`/messages?recipient=${tag()}`);
	await expect(page.getByText('No messages match these filters')).toBeVisible();
	await expect(page.getByRole('link', { name: 'Older' })).toHaveCount(0);
	await page.getByRole('link', { name: 'Clear filters' }).click();
	await expect(page).toHaveURL('/messages?range=1h');
});

test('a row opens the message with its attempts, timeline and details', async ({ page }) => {
	const t = tag();
	const [id] = await enqueue(recipients(t, 1));
	await allSent(page, `/messages?recipient=${t}`, 1);
	await rows(page).first().getByRole('link').click();
	await expect(page).toHaveURL(`/messages/${id}?list=recipient%3D${t}`);
	await expect(page).toHaveTitle('Message · commsgun');
	await expect(page.getByRole('heading', { level: 1, name: 'Message', exact: true })).toBeVisible();
	await expect(page.getByTestId('state-badge')).toHaveText('Sent');
	await expect(page.getByText('Email', { exact: true })).toBeVisible();
	await expect(page.getByTestId('recipient')).toHaveText(`${t}-0@example.test`);
	await expect(page.getByTestId('reason')).toHaveCount(0);

	const details = page.getByTestId('metadata');
	const field = (label: string) =>
		details
			.locator('div', { has: page.getByText(label, { exact: true }) })
			.locator('dd')
			.first();
	await expect(details.locator('dt')).toHaveText([
		'App',
		'Sender',
		'Provider',
		'Attempts',
		'Source IP',
		'Body size',
		'Provider message ID',
		'Request ID',
		'ID'
	]);
	await expect(field('ID')).toHaveText(id);
	await expect(field('App')).toHaveText('app');
	await expect(field('Sender')).toHaveText(appSender);
	await expect(field('Source IP')).toHaveText('127.0.0.1');
	await expect(field('Provider')).toHaveText('fake');
	await expect(field('Provider message ID')).toHaveText(`fake-${id}`);
	await expect(field('Attempts')).toHaveText('1');
	await expect(field('Body size')).toHaveText(/^\d+ B$/);

	await expect(page.getByTestId('timeline').getByRole('listitem')).toHaveText([
		// Just now; "Yesterday" and "Today" stand in it only where midnight has passed since.
		/Enqueued\s*(Yesterday )?\d{2}:\d{2}:\d{2}/,
		/Sent\s*(Today )?\d{2}:\d{2}:\d{2}/,
		/Expires\s*\d+ \w{3}, \d{2}:\d{2}:\d{2}/
	]);
	const attempts = page.getByTestId('attempt');
	await expect(attempts).toHaveCount(1);
	await expect(attempts.first()).toContainText('Attempt 1 · Accepted');
	await expect(attempts.first()).toContainText(/\d+ ms/);
	await expect(attempts.first().locator('time')).toBeVisible();
});

test('a failed message opens with the reason, on the first screen of a phone', async ({ page }) => {
	const createdAt = Date.now() - 60 * 60_000;
	const id = record({
		recipient: LONG,
		state: 'failed',
		createdAt,
		errorType: 'provider_unavailable',
		attempts: ['timeout', 'network', 'provider_unavailable']
	});
	await page.setViewportSize(viewport(390));
	await page.goto(`/messages/${id}`);
	const reason = page.getByTestId('reason');
	await expect(reason).toHaveText(/^\s*Failed after 3 attempts\.\s+Provider unavailable\.\s*$/);
	await expect(reason).toBeInViewport({ ratio: 1 });
	await expect(page.getByTestId('attempt')).toHaveText([
		/^\s*Attempt 3/,
		/^\s*Attempt 2/,
		/^\s*Attempt 1/
	]);
});

for (const javaScriptEnabled of [true, false]) {
	test.describe(javaScriptEnabled ? 'the way back' : 'the way back, without JavaScript', () => {
		test.use({ javaScriptEnabled });

		test('leads to the same list: after a reload, in a new tab, from an older page', async ({
			page,
			context
		}) => {
			const t = tag();
			const list = `/messages?range=7d&state=delivered&app=app&recipient=${t}`;
			for (let i = 0; i <= PAGE_SIZE; i++)
				record({
					recipient: `${t}@example.test`,
					state: 'delivered',
					createdAt: Date.now() - (i + 1) * 60_000
				});
			await page.goto(list);
			await page.getByRole('link', { name: 'Older' }).click();
			await expect(rows(page)).toHaveCount(1);
			const older = page.url();
			await rows(page).getByRole('link').click();
			await expect(page.getByRole('heading', { level: 1, name: 'Message', exact: true })).toBeVisible();
			const back = (p: Page) => p.getByRole('main').getByRole('link', { name: 'Messages' });

			await page.reload();
			await back(page).click();
			await expect(page).toHaveURL(older);
			await expect(rows(page)).toHaveCount(1);

			const tab = await context.newPage();
			await tab.goto((await rows(page).getByRole('link').getAttribute('href'))!);
			await back(tab).click();
			await expect(tab).toHaveURL(older);
		});

		test('of an unknown message too, and never to another site', async ({ page, baseURL }) => {
			const list = 'range=7d&state=failed';
			await page.goto(`/messages/does-not-exist?list=${encodeURIComponent(list)}`);
			await page.getByRole('link', { name: 'Back to messages' }).click();
			await expect(page).toHaveURL(`/messages?${list}`);

			const id = record({ recipient: LONG, state: 'delivered', createdAt: Date.now() });
			for (const hostile of [
				'//evil.example',
				'https://evil.example/?range=1h',
				'\\\\evil.example',
				'javascript:alert(1)',
				'?next=//evil.example#',
				'range=//evil.example&next=https://evil.example'
			]) {
				await page.goto(`/messages/${id}?list=${encodeURIComponent(hostile)}`);
				const href = await page
					.getByRole('main')
					.getByRole('link', { name: 'Messages' })
					.evaluate((a: HTMLAnchorElement) => a.href);
				const url = new URL(href);
				expect(url.origin, hostile).toBe(baseURL);
				expect(url.pathname, hostile).toBe('/messages');
				expect(url.searchParams.has('next'), hostile).toBe(false);
			}
		});
	});
}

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
	await openSheet(page, 'Filters');
	await expect(page.getByTestId('filters').getByLabel('Recipient')).toHaveValue(hostile);
	expect(dialogs).toBe(0);
	expect(await sideways(page)).toBe(0);
});

for (const theme of ['light', 'dark'] as const) {
	test.describe(`${theme} theme`, () => {
		test.use({ colorScheme: theme });

		test('the list, a page of it and a detail pass axe at every width', async ({ page }) => {
			const t = tag();
			const id = record({
				recipient: `${t}.${LONG}`,
				state: 'failed',
				createdAt: Date.now() - 60_000,
				errorType: 'timeout',
				attempts: ['network', 'timeout']
			});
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
	const id = record({
		recipient: `${t}.${LONG}`,
		state: 'failed',
		createdAt: Date.now() - 60_000,
		errorType: 'timeout',
		attempts: ['network', 'timeout']
	});
	await page.setViewportSize(viewport(390));
	for (const path of [`/messages?recipient=${t}`, `/messages/${id}`]) {
		await page.goto(path);
		await page.evaluate(() => document.fonts.ready);
		expect(await floor(page, 'main'), path).toEqual({ small: [], tiny: [] });
		await page.evaluate(() => (document.documentElement.style.fontSize = '200%'));
		expect(await sideways(page), `${path} at 200 % text`).toBe(0);
	}
});
