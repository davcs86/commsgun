// tenantkit: generated, do not edit
import { readFileSync } from 'node:fs';
import { expect, test, type Browser, type Page } from '@playwright/test';
import { person, signIn } from './env';

// The kit's section of signed-in devices (lib/devices-section.ts), where the app's lib/slots/account.ts lists it. The
// people of this run have a session for every test before, so each test ends those first.

test.skip(
	!readFileSync('src/lib/slots/account.ts', 'utf8').includes('devicesSection'),
	'ui/src/lib/slots/account.ts: list devicesSection of ../devices-section.js to test the signed-in devices'
);

const LINUX = 'Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0';
const PHONE =
	'Mozilla/5.0 (Linux; Android 15; Pixel 9) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Mobile Safari/537.36';

const rows = (page: Page) =>
	page.getByRole('list', { name: 'Signed-in devices' }).getByRole('listitem');

/** Signs person in once more, as another browser. */
async function elsewhere(browser: Browser, userAgent: string, javaScriptEnabled = true): Promise<Page> {
	const page = await (await browser.newContext({ userAgent, javaScriptEnabled })).newPage();
	await signIn(page, person);
	return page;
}

/** Account, with only this session left. */
async function alone(page: Page) {
	await page.goto('/account');
	const all = page.getByRole('button', { name: 'Sign out all other devices' });
	const none = page.getByText('No other devices are signed in.');
	await expect(all.or(none)).toBeVisible();
	if (await none.isVisible()) return;
	await page.waitForLoadState('networkidle');
	await all.click();
	const answer = page.getByRole('button', { name: /^Sign out \d+ devices?$/ });
	// A second click within half a second would not answer the question that the first one opened.
	await page.waitForTimeout(600);
	await answer.click();
	await expect(none).toBeVisible({ timeout: 30_000 });
}

test('Account lists the signed-in devices, and signing one out ends that session only', async ({ page, browser }) => {
	await signIn(page, person);
	await alone(page);
	const laptop = await elsewhere(browser, LINUX);
	const phone = await elsewhere(browser, PHONE);
	await page.goto('/account');
	await expect(rows(page)).toHaveCount(3);
	const here = rows(page).filter({ hasText: 'This device' });
	await expect(here).toContainText('Active now');
	await expect(here.getByRole('button')).toHaveCount(0);
	await expect(rows(page).filter({ hasText: 'Firefox on Linux' })).toContainText(
		/(Signed in|Last active) (just now|1 minute ago)/
	);
	// As far under the title as Card.Description, the lead text of the kit's other sections.
	const section = page.locator('[data-account-section]').filter({ has: page.getByText(/^Each row is a device/) });
	const title = (await section.getByRole('heading').boundingBox())!;
	const lead = (await section.getByText(/^Each row is a device/).boundingBox())!;
	expect(lead.y - title.y - title.height).toBeCloseTo(4, 0);
	await page.waitForLoadState('networkidle');
	await page.getByRole('button', { name: /^Sign out Firefox on Linux, / }).click();
	await expect(page.getByText('Signed out Firefox on Linux')).toBeVisible();
	await expect(rows(page)).toHaveCount(2);
	// The button went with its row (DESIGN 10).
	await expect(page.getByRole('heading', { level: 1, name: 'Account' })).toBeFocused();

	await laptop.goto('/account');
	await expect(laptop).toHaveURL(/\/login/);
	await phone.goto('/account');
	await expect(rows(phone)).toHaveCount(2);

	await alone(page);
	await expect(page.getByText('Signed out of all other devices')).toBeVisible();
	await phone.goto('/account');
	await expect(phone).toHaveURL(/\/login/);
	await page.reload();
	await expect(rows(page)).toHaveCount(1);
	await laptop.context().close();
	await phone.context().close();
});

test('signing out a device whose session is over already says that it is signed out', async ({ page, browser }) => {
	await signIn(page, person);
	await alone(page);
	const phone = await elsewhere(browser, PHONE);
	await page.goto('/account');
	await page.waitForLoadState('networkidle');
	// Over meanwhile, which is what the person asked for.
	await phone.getByRole('button', { name: 'Sign out', exact: true }).first().click();
	await expect(phone).toHaveURL(/\/login/);
	await page.getByRole('button', { name: /^Sign out Chrome on Android, / }).click();
	await expect(page.getByText('Signed out Chrome on Android')).toBeVisible();
	await expect(rows(page)).toHaveCount(1);
	await phone.context().close();
});

test('a double tap on Sign out does not sign out the device whose row takes its place', async ({ page, browser }) => {
	await signIn(page, person);
	await alone(page);
	const others = [];
	for (const agent of [LINUX, PHONE, LINUX, PHONE]) others.push(await elsewhere(browser, agent));
	const touch = await browser.newContext({
		storageState: await page.context().storageState(),
		viewport: { width: 390, height: 844 },
		hasTouch: true,
		isMobile: true
	});
	const phone = await touch.newPage();
	let left = 5;
	for (const gap of [150, 300, 450]) {
		await phone.goto('/account');
		await phone.waitForLoadState('networkidle');
		const button = rows(phone).getByRole('button').first();
		await button.evaluate((el) => el.scrollIntoView({ block: 'center' }));
		const at = (await button.boundingBox())!;
		const tap = () => phone.touchscreen.tap(at.x + at.width / 2, at.y + at.height / 2);
		await tap();
		await phone.waitForTimeout(gap);
		await tap();
		await expect(rows(phone)).toHaveCount(--left);
		await phone.waitForTimeout(1000);
		await phone.reload();
		await expect(rows(phone), `${gap} ms`).toHaveCount(left);
	}
	for (const other of [touch, ...others.map((o) => o.context())]) await other.close();
});

test('without JavaScript a device is signed out, and all others once the page has asked', async ({ page, browser }) => {
	await signIn(page, person);
	await alone(page);
	const laptop = await elsewhere(browser, LINUX);
	const phone = await elsewhere(browser, PHONE);
	const plain = await elsewhere(browser, LINUX, false);
	await plain.goto('/account');
	await plain.getByRole('button', { name: /^Sign out Chrome on Android, / }).click();
	await expect(plain.getByText('Signed out Chrome on Android')).toBeVisible();
	await expect(rows(plain)).toHaveCount(3);

	await plain.getByRole('button', { name: 'Sign out all other devices' }).click();
	const question = plain.getByRole('group', { name: 'Sign out all other devices?' });
	await expect(question).toContainText(
		'You’ll be signed out on 2 other devices. This device stays signed in.'
	);
	await question.getByRole('link', { name: 'Cancel' }).click();
	await expect(question).toHaveCount(0);
	await expect(rows(plain)).toHaveCount(3);
	await plain.getByRole('button', { name: 'Sign out all other devices' }).click();
	await question.getByRole('button', { name: 'Sign out 2 devices' }).click();
	await expect(plain.getByText('Signed out of all other devices')).toBeVisible();
	await expect(rows(plain)).toHaveCount(1);
	await laptop.goto('/account');
	await expect(laptop).toHaveURL(/\/login/);
	for (const other of [laptop, phone, plain]) await other.context().close();
});
