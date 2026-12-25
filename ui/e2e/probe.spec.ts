import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { floor, ops, opsMissing, rows, sideways, tag } from './commsgun';
import { test as throughEdge } from './edge';
import {
	endSession,
	member,
	nobody,
	origin,
	person,
	personRole,
	signIn,
	signInUnder
} from './env';
import { viewport, WIDTHS } from './views';

// The hello-world probe (legacy e2e/probe.spec.ts) against the API this checkout builds: sent as app ops, which the
// run's COMMSGUN_CONFIG must have; without it only the tests of a missing app run.

const TITLE = 'Send probe';
// The UI reads the client address from this header (scripts/ui-e2e.sh) and forwards it as the probe's source.
const CLIENT_ADDRESS = '203.0.113.9';
test.use({ extraHTTPHeaders: { 'x-forwarded-for': CLIENT_ADDRESS } });

const sheet = (page: Page) => page.getByRole('dialog', { name: TITLE });
const send = (page: Page) => sheet(page).getByRole('button', { name: 'Send', exact: true });
const destination = (page: Page) => sheet(page).getByRole('textbox');
const status = (page: Page) => sheet(page).getByRole('status');
const alert = (page: Page) => sheet(page).getByRole('alert');
const key = (page: Page) => sheet(page).locator('input[name="idempotency-key"]').inputValue();
const toast = (page: Page) => page.locator('[data-sonner-toast]');
const NO_ANSWER = 'No answer. This may not be sent. Send again.';

async function openProbe(page: Page) {
	await page.goto('/');
	await page.waitForLoadState('networkidle');
	await expect(async () => {
		if (!(await sheet(page).isVisible()))
			await page.getByRole('main').getByRole('link', { name: 'Send probe' }).click();
		await expect(sheet(page)).toBeVisible({ timeout: 1000 });
	}).toPass();
}

async function closeProbe(page: Page) {
	await page.keyboard.press('Escape');
	await expect(sheet(page)).toBeHidden();
}

/** Closes the sheet and opens it again, on the same page. */
async function reopenProbe(page: Page) {
	await closeProbe(page);
	await page.getByRole('main').getByRole('link', { name: 'Send probe' }).click();
	await expect(sheet(page)).toBeVisible();
}

/** The API holds one message to each of these addresses and no other that has the tag. */
async function expectHeld(page: Page, t: string, addresses: string[]) {
	await page.goto(`/messages?recipient=${t}`);
	await expect(rows(page)).toHaveCount(addresses.length);
	for (const to of addresses) await expect(rows(page).filter({ hasText: to })).toHaveCount(1);
}

async function chooseSms(page: Page) {
	await sheet(page).getByRole('radio', { name: 'SMS' }).check();
}

/** The message id in a form action's answer, as SvelteKit serialises it (devalue: an array of values by index). */
function messageIdOf(data: string): string {
	const values = JSON.parse(data) as unknown[];
	const result = values.find(
		(v): v is { messageId: number } => typeof v === 'object' && v !== null && 'messageId' in v
	);
	expect(result, 'the answer has a message id').toBeDefined();
	return String(values[result!.messageId]);
}

/** The message the status links to. */
const viewed = async (page: Page) =>
	(await status(page).getByRole('link', { name: 'View message' }).getAttribute('href')) ?? '';

test.beforeEach(async ({ page }) => {
	await signIn(page, person);
});

test.describe('with app ops', () => {
	// scripts/smoke-contract.sh gives the run app ops (SMOKE_SERVICES keys it), so these never skip.
	test.beforeAll(() => expect(ops, opsMissing).toBeDefined());
	const sender = ops?.channels.email?.default_sender;

	test('Send probe opens the form in a sheet over the overview', async ({ page }) => {
		await openProbe(page);
		await expect(page).toHaveURL('/probe');
		await expect(page.getByRole('heading', { level: 1, name: 'Overview' })).toBeAttached();
		await expect(sheet(page).getByRole('radio', { name: 'Email' })).toBeChecked();
		await expect(sheet(page).getByText('Provider: fake')).toBeVisible();
		await expect(sheet(page).getByLabel('Destination email')).toHaveValue('');
		if (sender) await expect(sheet(page).getByText(`From: ${sender}`)).toBeVisible();
		await sheet(page).getByRole('button', { name: 'Close' }).first().click();
		await expect(sheet(page)).toBeHidden();
		await expect(page).toHaveURL('/');
	});

	test('an email probe is queued once, from the browser address, and links to its message', async ({
		page
	}) => {
		const to = `${tag()}@example.test`;
		await openProbe(page);
		await destination(page).fill(to);
		await send(page).click();
		await expect(status(page)).toContainText('Probe queued.');
		const href = await viewed(page);
		await status(page).getByRole('link', { name: 'View message' }).click();
		await expect(page).toHaveURL(href);
		await expect(sheet(page)).toBeHidden();
		const meta = page.getByTestId('metadata');
		const field = (label: string) =>
			meta
				.locator('div', { has: page.getByText(label, { exact: true }) })
				.locator('dd')
				.first();
		await expect(field('App')).toHaveText('ops');
		await expect(page.getByTestId('recipient')).toHaveText(to);
		await expect(field('Source IP')).toHaveText(CLIENT_ADDRESS);
	});

	test('another address after a success is a new probe; resending a submission is the same one', async ({
		page
	}) => {
		await openProbe(page);
		await destination(page).fill(`${tag()}@example.test`);
		await send(page).click();
		await expect(status(page)).toContainText('Probe queued.');
		const first = await viewed(page);
		// Send is gone until the probe is another one, and the focus it had is on Close.
		await expect(send(page)).toHaveCount(0);
		// The other Close is the cross in the sheet's corner.
		const close = sheet(page).locator('form').getByRole('button', { name: 'Close' });
		await expect(close).toBeFocused();
		await expect(sheet(page).getByRole('button', { name: 'Cancel' })).toHaveCount(0);
		await destination(page).fill(`${tag()}@example.test`);
		await expect(status(page)).toHaveText('');
		await send(page).click();
		await expect(status(page)).toContainText('Probe queued.');
		expect(await viewed(page)).not.toBe(first);
		await close.click();
		await expect(sheet(page)).toBeHidden();
		await expect(page).toHaveURL('/');

		// The same submission twice, as a browser resends a form: one key, one probe.
		const key = crypto.randomUUID();
		const form = {
			channel: 'email',
			to: `${tag()}@example.test`,
			'idempotency-key': key,
			provider_email: 'fake',
			provider_sms: ''
		};
		const ids: string[] = [];
		for (let i = 0; i < 2; i++) {
			const res = await page.request.post('/probe', {
				form,
				headers: {
					origin,
					accept: 'application/json',
					'x-sveltekit-action': 'true'
				}
			});
			expect(res.status()).toBe(200);
			const body = (await res.json()) as { type: string; data: string };
			expect(body.type).toBe('success');
			ids.push(messageIdOf(body.data));
		}
		expect(ids[1]).toBe(ids[0]);
	});

	test('a double click sends one probe', async ({ page }) => {
		const t = tag();
		await openProbe(page);
		await destination(page).fill(`${t}@example.test`);
		await send(page).dblclick();
		await expect(status(page)).toContainText('Probe queued.');
		await page.goto(`/messages?recipient=${t}`);
		await expect(rows(page)).toHaveCount(1);
	});

	test('a hostile or overlong destination is refused on the field and never sent', async ({
		page
	}) => {
		let dialogs = 0;
		page.on('dialog', (d) => {
			dialogs++;
			void d.dismiss();
		});
		await page.setViewportSize(viewport(390));
		await openProbe(page);
		for (const value of [
			'<script>alert(1)</script>',
			'Me <me@example.com>',
			`${'a'.repeat(400)}@example.com`
		]) {
			await destination(page).fill(value);
			await send(page).click();
			await expect(sheet(page).getByText('Enter one valid email address.')).toBeVisible();
			await expect(destination(page)).toHaveAttribute('aria-invalid', 'true');
			await expect(destination(page)).toBeFocused();
			expect(await sideways(page)).toBe(0);
		}
		await destination(page).fill('me@example.com');
		await expect(sheet(page).getByText('Enter one valid email address.')).toHaveCount(0);
		expect(dialogs).toBe(0);
		await page.goto('/messages?app=ops&recipient=script');
		await expect(page.getByText('No messages match these filters')).toBeVisible();
	});

	test('options that changed since the form opened are reloaded, and nothing is sent', async ({
		page
	}) => {
		const t = tag();
		await openProbe(page);
		await destination(page).fill(`${t}@example.test`);
		// The provider the person saw is not the API's any more.
		await sheet(page)
			.locator('input[name="provider_email"]')
			.evaluate((el: HTMLInputElement) => (el.value = 'other'));
		await send(page).click();
		await expect(alert(page)).toHaveText(
			'Couldn’t send. The configuration changed. Options were reloaded; check them and send again.'
		);
		await expect(status(page)).toHaveText('');
		await expect(sheet(page).locator('input[name="provider_email"]')).toHaveValue('fake');
		await page.goto(`/messages?recipient=${t}`);
		await expect(page.getByText('No messages match these filters')).toBeVisible();
	});

	test('sending again after the options were reloaded sends the probe', async ({ page }) => {
		await openProbe(page);
		await destination(page).fill(`${tag()}@example.test`);
		await sheet(page)
			.locator('input[name="provider_email"]')
			.evaluate((el: HTMLInputElement) => (el.value = 'other'));
		await send(page).click();
		await expect(alert(page)).toHaveText(
			'Couldn’t send. The configuration changed. Options were reloaded; check them and send again.'
		);
		await expect(status(page)).toHaveText('');
		await send(page).click();
		await expect(status(page)).toContainText('Probe queued.');
	});

	throughEdge('a probe that does not leave says why, and keeps the form', async ({
		page,
		context,
		edge
	}) => {
		await openProbe(page);
		const to = `${tag()}@example.test`;
		await destination(page).fill(to);
		await context.setOffline(true);
		await send(page).click();
		await expect(alert(page)).toHaveText(
			'Couldn’t send. No connection, so this wasn’t sent. Try again when you’re back online.'
		);
		await expect(send(page)).toBeFocused();
		await context.setOffline(false);
		await expect(destination(page)).toHaveValue(to);
		await send(page).click();
		await expect(status(page)).toContainText('Probe queued.');
		await expect(alert(page)).toHaveCount(0);
	});

	throughEdge('a probe whose answer was lost can be sent again without a second message', async ({
		page,
		edge
	}) => {
		const t = tag();
		await openProbe(page);
		await destination(page).fill(`${t}@example.test`);
		const lost = edge.lose('POST /probe');
		await send(page).click();
		await expect(alert(page)).toHaveText(NO_ANSWER);
		await expect(send(page)).toBeFocused();
		expect(lost.answered).toEqual([200]);
		// An edge that lost its way to the UI does not know either, whatever status it gives.
		for (const status of [502, 503] as const) {
			edge.refuse('POST /probe', status);
			await send(page).click();
			await expect(send(page)).not.toHaveAttribute('aria-busy');
			await expect(alert(page)).toHaveText(NO_ANSWER);
		}
		edge.mend();
		await send(page).click();
		await expect(status(page)).toContainText('Probe queued.');
		await page.goto(`/messages?recipient=${t}`);
		await expect(rows(page)).toHaveCount(1);
	});

	throughEdge('a probe that is changed after no answer is another one', async ({ page, edge }) => {
		const t = tag();
		await openProbe(page);
		await destination(page).fill(`${t}-1@example.test`);
		const lost = edge.lose('POST /probe');
		await send(page).click();
		await expect(alert(page)).toHaveText(NO_ANSWER);
		expect(lost.answered).toEqual([200]);
		edge.mend();
		await destination(page).fill(`${t}-2@example.test`);
		await send(page).click();
		await expect(status(page)).toContainText('Probe queued.');
		await expectHeld(page, t, [`${t}-1@example.test`, `${t}-2@example.test`]);
	});

	throughEdge('each probe is posted under its own key, not the one that once gives the form', async ({
		page,
		edge
	}) => {
		const t = tag();
		await openProbe(page);
		const posted = async (to: string) => {
			await destination(page).fill(to);
			const own = await key(page);
			const request = page.waitForRequest((r) => r.method() === 'POST');
			await send(page).click();
			expect(new URLSearchParams((await request).postData() ?? '').get('idempotency-key')).toBe(own);
			return own;
		};
		edge.lose('POST /probe');
		const first = await posted(`${t}-1@example.test`);
		await expect(alert(page)).toHaveText(NO_ANSWER);
		edge.mend();
		expect(await posted(`${t}-2@example.test`)).not.toBe(first);
		await expect(status(page)).toContainText('Probe queued.');
	});

	throughEdge('a probe that is typed again after no answer is the same one', async ({
		page,
		edge
	}) => {
		const t = tag();
		await openProbe(page);
		await destination(page).fill(`${t}@example.test`);
		const first = await key(page);
		const lost = edge.lose('POST /probe');
		await send(page).click();
		await expect(alert(page)).toHaveText(NO_ANSWER);
		expect(lost.answered).toEqual([200]);
		edge.mend();
		await destination(page).press('End');
		await page.keyboard.type('x');
		expect(await key(page)).not.toBe(first);
		await page.keyboard.press('Backspace');
		await expect(destination(page)).toHaveValue(`${t}@example.test`);
		await expect(destination(page)).toBeFocused();
		expect(await key(page)).toBe(first);
		await send(page).click();
		await expect(status(page)).toContainText('Probe queued.');
		await expectHeld(page, t, [`${t}@example.test`]);
	});

	throughEdge('a probe without an answer is still there when its sheet is opened again', async ({
		page,
		edge
	}) => {
		const t = tag();
		await openProbe(page);
		await destination(page).fill(`${t}@example.test`);
		const first = await key(page);
		const lost = edge.lose('POST /probe');
		await send(page).click();
		await expect(alert(page)).toHaveText(NO_ANSWER);
		expect(lost.answered).toEqual([200]);
		edge.mend();
		await reopenProbe(page);
		await expect(alert(page)).toHaveText(NO_ANSWER);
		await expect(destination(page)).toHaveValue(`${t}@example.test`);
		expect(await key(page)).toBe(first);
		await send(page).click();
		await expect(status(page)).toContainText('Probe queued.');
		await page.goto(`/messages?recipient=${t}`);
		await expect(rows(page)).toHaveCount(1);
	});

	throughEdge('a second failure after no answer does not say that the probe was not sent', async ({
		page,
		context,
		edge
	}) => {
		const t = tag();
		await openProbe(page);
		await destination(page).fill(`${t}@example.test`);
		const first = await key(page);
		const lost = edge.lose('POST /probe');
		await send(page).click();
		await expect(alert(page)).toHaveText(NO_ANSWER);
		expect(lost.answered).toEqual([200]);
		edge.mend();
		await context.setOffline(true);
		await send(page).click();
		const again =
			'Couldn’t send again. No connection. Try again when you’re back online. It may have been sent the first time.';
		await expect(alert(page)).toHaveText(again);
		await context.setOffline(false);
		await reopenProbe(page);
		await expect(alert(page)).toHaveText(again);
		await expect(destination(page)).toHaveValue(`${t}@example.test`);
		expect(await key(page)).toBe(first);
		await send(page).click();
		await expect(status(page)).toContainText('Probe queued.');
		await expectHeld(page, t, [`${t}@example.test`]);
	});

	throughEdge('a sheet that is opened again before the answer has the probe and is told it', async ({
		page,
		edge
	}) => {
		const t = tag();
		await openProbe(page);
		await destination(page).fill(`${t}@example.test`);
		const first = await key(page);
		const held = edge.hold('POST /probe');
		await send(page).click();
		await expect.poll(() => held.asked).toBe(1);
		await reopenProbe(page);
		await expect(destination(page)).toHaveValue(`${t}@example.test`);
		expect(await key(page)).toBe(first);
		held.lose = true;
		held.release();
		await expect(alert(page)).toHaveText(NO_ANSWER);
		await expect(toast(page)).toHaveCount(0);
		expect(held.answered).toEqual([200]);
		edge.mend();
		await send(page).click();
		await expect(status(page)).toContainText('Probe queued.');
		await expectHeld(page, t, [`${t}@example.test`]);
	});

	throughEdge('a probe that is sent again before its answer is told once', async ({ page, edge }) => {
		const t = tag();
		await openProbe(page);
		await destination(page).fill(`${t}@example.test`);
		const older = edge.hold('POST /probe');
		await send(page).click();
		await expect.poll(() => older.asked).toBe(1);
		await reopenProbe(page);
		const newer = edge.hold('POST /probe');
		await send(page).click();
		await expect.poll(() => newer.asked).toBe(1);
		// The older one's failure says nothing while the newer one is on its way.
		older.lose = true;
		older.release();
		await expect.poll(() => older.answered).toEqual([200]);
		newer.release();
		await expect(status(page)).toContainText('Probe queued.');
		await expect(alert(page)).toHaveCount(0);
		await expect(toast(page)).toHaveCount(0);
		await expectHeld(page, t, [`${t}@example.test`]);
	});

	throughEdge('a probe without an answer is still there after another page was open', async ({
		page,
		edge
	}) => {
		const t = tag();
		const nav = (name: string) => page.getByRole('link', { name, exact: true }).first().click();
		await openProbe(page);
		await destination(page).fill(`${t}@example.test`);
		const held = edge.hold('POST /probe');
		await send(page).click();
		await expect.poll(() => held.asked).toBe(1);
		await closeProbe(page);
		await nav('Messages');
		await expect(page.getByRole('heading', { level: 1, name: 'Messages' })).toBeVisible();
		held.lose = true;
		held.release();
		await expect(toast(page)).toHaveText(NO_ANSWER);
		edge.mend();
		await nav('Overview');
		await expect(page.getByRole('heading', { level: 1, name: 'Overview' })).toBeVisible();
		await page.getByRole('main').getByRole('link', { name: 'Send probe' }).click();
		await expect(alert(page)).toHaveText(NO_ANSWER);
		await expect(destination(page)).toHaveValue(`${t}@example.test`);
		await send(page).click();
		await expect(status(page)).toContainText('Probe queued.');
		await expectHeld(page, t, [`${t}@example.test`]);
	});

	throughEdge('the toast of a probe goes once its form tells what became of it', async ({
		page,
		edge
	}) => {
		const t = tag();
		await page.setViewportSize(viewport(390));
		await openProbe(page);
		await destination(page).fill(`${t}@example.test`);
		const held = edge.hold('POST /probe');
		await send(page).click();
		await expect.poll(() => held.asked).toBe(1);
		await closeProbe(page);
		held.lose = true;
		held.release();
		await expect(toast(page)).toHaveText(NO_ANSWER);
		edge.mend();
		await page.getByRole('main').getByRole('link', { name: 'Send probe' }).click();
		await expect(alert(page)).toHaveText(NO_ANSWER);
		// Well before its nine seconds are over.
		await expect(toast(page)).toHaveCount(0, { timeout: 2000 });
		await send(page).click();
		await expect(status(page)).toContainText('Probe queued.');
		await expect(toast(page)).toHaveCount(0, { timeout: 1000 });
		await expectHeld(page, t, [`${t}@example.test`]);
	});

	throughEdge('a probe without an answer is not shown to another person who signs in', async ({
		page,
		edge
	}) => {
		const other = { username: nobody(), password: `${nobody()}-${nobody()}` };
		await page.goto('/admin/users/new');
		await page.getByLabel('Username').fill(other.username);
		await page.getByLabel('Password', { exact: true }).fill(other.password);
		await page.getByLabel('Repeat the password').fill(other.password);
		await page.getByRole('checkbox', { name: personRole, exact: true }).check();
		await page.getByRole('button', { name: 'Add user' }).click();
		await expect(page).toHaveURL(/\/admin\/users(\?|$)/);

		await openProbe(page);
		await destination(page).fill(`${tag()}@example.test`);
		const first = await key(page);
		edge.lose('POST /probe');
		await send(page).click();
		await expect(alert(page)).toHaveText(NO_ANSWER);
		edge.mend();
		await closeProbe(page);
		// As from another tab, so what this one remembers is still there.
		await signInUnder(page, other);
		await page.getByRole('main').getByRole('link', { name: 'Send probe' }).click();
		await expect(sheet(page)).toBeVisible();
		await expect(destination(page)).toHaveValue('');
		await expect(alert(page)).toHaveCount(0);
		expect(await key(page)).not.toBe(first);
	});

	test('after the session has ended a probe is told as not sent, and goes out once signed in again', async ({
		page
	}) => {
		const t = tag();
		await openProbe(page);
		await destination(page).fill(`${t}@example.test`);
		await endSession(page);
		await send(page).click();
		await expect(alert(page)).toContainText(
			'Couldn’t send. You’ve been signed out, so this wasn’t sent. Sign in, then send again.'
		);
		// A new tab, so what was typed stays here.
		await expect(alert(page).getByRole('link', { name: 'Sign in' })).toHaveAttribute(
			'target',
			'_blank'
		);
		await expect(destination(page)).toHaveValue(`${t}@example.test`);

		await signInUnder(page, member);
		await send(page).click();
		await expect(alert(page)).toContainText(
			'Couldn’t send. Someone else is signed in on this device.'
		);
		await expect(alert(page).getByRole('button', { name: 'Reload' })).toBeVisible();

		await signInUnder(page, person);
		await send(page).click();
		await expect(status(page)).toContainText('Probe queued.');
		await page.goto(`/messages?recipient=${t}`);
		await expect(rows(page)).toHaveCount(1);
	});

	throughEdge('what is typed while a probe is on its way stays, and is another probe', async ({
		page,
		edge
	}) => {
		const t = tag();
		await openProbe(page);
		await destination(page).fill(`${t}-1@example.test`);
		const held = edge.hold('POST /probe');
		await send(page).click();
		await expect(send(page)).toHaveAttribute('aria-busy', 'true');
		const first = await key(page);
		await destination(page).fill(`${t}-2@example.test`);
		held.release();
		await expect(send(page)).not.toHaveAttribute('aria-busy');
		await expect(toast(page)).toHaveText('Probe queued');
		await expect(status(page)).toHaveText('');
		await expect(destination(page)).toHaveValue(`${t}-2@example.test`);
		expect(await key(page)).not.toBe(first);
		await send(page).click();
		await expect(status(page)).toContainText('Probe queued.');
		await expectHeld(page, t, [`${t}-1@example.test`, `${t}-2@example.test`]);
	});

	throughEdge('a probe whose sheet was closed before its answer is told in a toast', async ({
		page,
		edge
	}) => {
		const leave = async (provider = 'fake') => {
			await openProbe(page);
			await destination(page).fill(`${tag()}@example.test`);
			await sheet(page)
				.locator('input[name="provider_email"]')
				.evaluate((el: HTMLInputElement, seen) => (el.value = seen), provider);
			const held = edge.hold('POST /probe');
			await send(page).click();
			await expect.poll(() => held.asked).toBe(1);
			await closeProbe(page);
			return held;
		};
		(await leave()).release();
		await expect(toast(page)).toHaveText('Probe queued');
		await expect(page).toHaveURL('/');

		(await leave('other')).release();
		await expect(toast(page)).toHaveText(
			'Couldn’t send. The configuration changed. Options were reloaded; check them and send again.'
		);

		const lost = await leave();
		lost.lose = true;
		lost.release();
		await expect(toast(page)).toHaveText(NO_ANSWER);
	});

	test('each opening of the sheet starts an empty form with a key of its own', async ({ page }) => {
		const keys: string[] = [];
		const reopen = async () => {
			await reopenProbe(page);
			await expect(destination(page)).toHaveValue('');
			await expect(status(page)).toHaveText('');
			await expect(alert(page)).toHaveCount(0);
			await expect(send(page)).toBeVisible();
			keys.push(await key(page));
		};
		await openProbe(page);
		keys.push(await key(page));
		await reopen();
		// One that was sent, and one that the server refused.
		await destination(page).fill(`${tag()}@example.test`);
		await send(page).click();
		await expect(status(page)).toContainText('Probe queued.');
		await reopen();
		await destination(page).fill(`${tag()}@example.test`);
		await sheet(page)
			.locator('input[name="provider_email"]')
			.evaluate((el: HTMLInputElement) => (el.value = 'other'));
		await send(page).click();
		await expect(alert(page)).toContainText('The configuration changed.');
		await expect(send(page)).toBeFocused();
		await reopen();
		expect(new Set(keys).size).toBe(keys.length);
	});

	test('a sheet opened again asks the server again', async ({ page }) => {
		await openProbe(page);
		const asked = page.waitForResponse((r) => new URL(r.url()).pathname === '/probe/__data.json', {
			timeout: 5000
		});
		await reopenProbe(page);
		await asked;
	});

	test('a double click on Send probe opens one sheet, which one Back closes', async ({ page }) => {
		await page.goto('/?range=7d');
		await page.waitForLoadState('networkidle');
		await page.getByRole('main').getByRole('link', { name: 'Send probe' }).dblclick();
		await expect(sheet(page)).toBeVisible();
		await sheet(page).getByRole('button', { name: 'Cancel' }).click();
		await expect(sheet(page)).toBeHidden();
		await expect(page).toHaveURL('/?range=7d');
	});

	test('SMS shows that no provider is configured, and the probe is held', async ({ page }) => {
		expect(ops?.channels.sms, 'COMMSGUN_CONFIG: app ops has an sms channel').toBeDefined();
		await openProbe(page);
		await destination(page).fill('me@example.com');
		await chooseSms(page);
		await expect(sheet(page).getByText(/held, not delivered/)).toHaveText(
			'No provider: held, not delivered'
		);
		await expect(sheet(page).getByLabel('Destination phone number')).toHaveValue('');
		await expect(sheet(page).getByText('From:')).toHaveCount(0);
		await destination(page).fill('not a number');
		await send(page).click();
		await expect(sheet(page).getByText('Enter a number in international format')).toBeVisible();
		await destination(page).fill('+15551234567');
		await send(page).click();
		await expect(status(page)).toContainText('Probe accepted and held.');
		await status(page).getByRole('link', { name: 'View message' }).click();
		await expect(page.getByTestId('held')).toContainText('Held: no SMS provider configured');
	});

	test.describe('without JavaScript', () => {
		test.use({ javaScriptEnabled: false });

		test('Send probe is its own page that sends and answers', async ({ page }) => {
			await page.goto('/');
			await page.getByRole('main').getByRole('link', { name: 'Send probe' }).click();
			await expect(page).toHaveURL('/probe');
			await expect(page.getByRole('heading', { level: 1, name: TITLE })).toBeVisible();
			await expect(page).toHaveTitle('Send probe · commsgun');
			await page.getByLabel('Destination email').fill('not an address');
			await page.getByRole('button', { name: 'Send', exact: true }).click();
			await expect(page.getByText('Enter one valid email address.')).toBeVisible();
			await page.getByLabel('Destination email').fill(`${tag()}@example.test`);
			await page.getByRole('button', { name: 'Send', exact: true }).click();
			await expect(page.getByRole('status').filter({ hasText: 'Probe queued.' })).toBeVisible();
		});

		test('another address with the key of the probe before it is another probe', async ({ page }) => {
			const t = tag();
			const used = page.locator('input[name="idempotency-key"]');
			const sendTo = async (to: string) => {
				await page.getByLabel('Destination email').fill(to);
				await page.getByRole('button', { name: 'Send', exact: true }).click();
				await expect(page.getByRole('status').filter({ hasText: 'Probe queued.' })).toBeVisible();
			};
			await page.goto('/probe');
			const first = await used.inputValue();
			await sendTo(`${t}-1@example.test`);
			// As the page keeps it after no answer, which nothing here can take away.
			await used.evaluate((el: HTMLInputElement, key) => (el.value = key), first);
			await sendTo(`${t}-2@example.test`);
			await expectHeld(page, t, [`${t}-1@example.test`, `${t}-2@example.test`]);
		});
	});

	for (const theme of ['light', 'dark'] as const) {
		test.describe(`${theme} theme`, () => {
			test.use({ colorScheme: theme });

			test('the sheet, with an answer and a refused field, passes axe at every width', async ({
				page
			}) => {
				for (const width of WIDTHS) {
					await page.setViewportSize(viewport(width));
					await openProbe(page);
					expect.soft((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
					await destination(page).fill('nope');
					await send(page).click();
					await expect(sheet(page).getByText('Enter one valid email address.')).toBeVisible();
					expect.soft((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
					await page.goto('/probe');
					expect.soft((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
				}
			});
		});
	}

	test('at 390 px the sheet keeps the floor and does not scroll sideways', async ({ page }) => {
		await page.setViewportSize(viewport(390));
		await openProbe(page);
		await page.evaluate(() => document.fonts.ready);
		expect(await floor(page, '[role="dialog"]')).toEqual({
			small: [],
			tiny: []
		});
		expect(await sideways(page)).toBe(0);
	});

	// Last: it spends app ops's SMS minute, so no probe test after it sends an SMS.
	test('a rate-limited probe says which limit and when to retry', async ({ page }) => {
		const perMinute = ops?.channels.sms?.per_minute ?? 0;
		expect(
			perMinute,
			'COMMSGUN_CONFIG: app ops has an sms channel with per_minute 1 to 10'
		).toBeGreaterThanOrEqual(1);
		expect(
			perMinute,
			'COMMSGUN_CONFIG: app ops has an sms channel with per_minute 1 to 10'
		).toBeLessThanOrEqual(10);
		await openProbe(page);
		await chooseSms(page);
		await expect(async () => {
			await destination(page).fill(`+1555${Math.floor(1e6 + Math.random() * 8e6)}`);
			await send(page).click();
			await expect(alert(page)).toContainText(
				/Couldn’t send\.\s+The ops per-minute limit is reached\.\s+Try again in \d+ s\./,
				{ timeout: 2000 }
			);
		}).toPass({ timeout: 30_000 });
	});
});

// Without app ops the form explains and offers no Send: src/routes/(app)/probe/page.test.ts, since this run always has it.

test('someone without probe:send is refused the form', async ({ browser, baseURL }) => {
	const context = await browser.newContext({ baseURL });
	const page = await context.newPage();
	await signIn(page, member);
	await page.goto('/probe');
	await expect(
		page.getByText(
			'Your account can sign in but cannot send probes. Ask an administrator for access.'
		)
	).toBeVisible();
	await expect(page.getByRole('button', { name: 'Send', exact: true })).toHaveCount(0);
	await context.close();
});

test('POST /probe refuses another origin and a signed-out caller', async ({
	page,
	playwright,
	baseURL
}) => {
	const form = {
		channel: 'email',
		to: 'me@example.com',
		'idempotency-key': crypto.randomUUID(),
		provider_email: 'fake',
		provider_sms: ''
	};
	const foreign = await page.request.post('/probe', {
		form,
		headers: { origin: 'https://evil.example' },
		maxRedirects: 0
	});
	expect(foreign.status()).toBe(403);
	const anon = await playwright.request.newContext({ baseURL });
	const res = await anon.post('/probe', {
		form,
		headers: { origin, accept: 'text/html' },
		maxRedirects: 0
	});
	expect(res.status()).toBe(303);
	expect(res.headers().location).toContain('/login');
	await anon.dispose();
});
