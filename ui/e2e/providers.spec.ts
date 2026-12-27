import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { enqueue, floor, recipients, sideways, tag } from './commsgun';
import { member, origin, person, signIn } from './env';
import { viewport, WIDTHS } from './views';

// The providers that send, against the API this checkout builds. Every provider added here is a second fake one: a
// real type that is enabled would take the run's messages off the host.

const TITLE = 'Add provider';
const list = (page: Page) => page.getByRole('list', { name: 'Providers' });
const row = (page: Page, name: string) =>
	list(page)
		.getByRole('listitem')
		.filter({ has: page.getByText(name, { exact: true }) });
const toast = (page: Page) => page.locator('[data-sonner-toast]');

async function open(page: Page, name: string) {
	const edit = row(page, name).getByRole('link', { name: `Edit ${name}` });
	if (!(await edit.isVisible())) await row(page, name).locator('summary').click();
	await expect(edit).toBeVisible();
	return row(page, name);
}

async function openAdd(page: Page) {
	await page.goto('/providers');
	await page.waitForLoadState('networkidle');
	await page.getByRole('main').getByRole('link', { name: TITLE }).click();
	const sheet = page.getByRole('dialog', { name: TITLE });
	await expect(sheet).toBeVisible();
	return sheet;
}

/** Posts a form of these pages as the signed-in person's browser does without JavaScript. */
const post = (page: Page, path: string, form: Record<string, string>) =>
	page.request.post(path, { form, headers: { origin, accept: 'text/html' }, maxRedirects: 0 });

/** Adds a second fake email provider beside the run's own. */
async function second(page: Page, name: string, limits: Record<string, string> = {}) {
	const form = { type: 'email/fake', label: name, per_minute: '60', per_day: '100', ...limits };
	expect((await post(page, '/providers/new', form)).status()).toBe(303);
}

/** The provider each of these messages went through, once all are sent. */
async function senders(page: Page, ids: string[]): Promise<string[]> {
	const names: string[] = [];
	for (const id of ids) {
		await expect(async () => {
			await page.goto(`/messages/${id}`);
			await expect(page.getByTestId('attempt')).toHaveCount(1, { timeout: 1000 });
		}).toPass({ timeout: 20_000 });
		const field = page
			.getByTestId('metadata')
			.locator('div', { has: page.getByText('Provider', { exact: true }) });
		const name = (await field.locator('dd').innerText()).trim();
		await expect(page.getByTestId('attempt')).toContainText(`${name} · accepted`);
		names.push(name);
	}
	return names.sort();
}

test.beforeEach(async ({ page }) => {
	await signIn(page, person);
});

// Only the run's own provider may be left for the other files' messages.
test.afterEach(async ({ browser, baseURL }) => {
	const context = await browser.newContext({ baseURL, javaScriptEnabled: false });
	const page = await context.newPage();
	await signIn(page, person);
	await page.goto('/providers');
	const ids = await list(page)
		.locator('input[name="id"]')
		.evaluateAll((els) => els.map((el) => (el as HTMLInputElement).value));
	for (const id of ids.filter((i) => i !== 'fake')) {
		await post(page, '/providers?/delete', { channel: 'email', id, confirmed: 'yes' });
	}
	await page.goto('/providers');
	await expect(list(page).getByRole('listitem')).toHaveCount(1);
	await context.close();
});

test('messages go to the enabled providers in turn', async ({ page }) => {
	const name = `Second ${tag()}`;
	await second(page, name);
	const ids = await enqueue(recipients(tag(), 4));
	expect(await senders(page, ids)).toEqual(['Fake', 'Fake', name, name].sort());
});

test('a provider at its limit is left out, and the others send on', async ({ page }) => {
	const name = `Small ${tag()}`;
	await second(page, name, { per_day: '1', per_month: '500' });
	const ids = await enqueue(recipients(tag(), 4));
	expect(await senders(page, ids)).toEqual(['Fake', 'Fake', 'Fake', name].sort());
	await page.goto('/');
	const usage = page.getByRole('region', { name: 'Provider usage' });
	const mine = usage.getByRole('listitem').filter({ hasText: name });
	await expect(mine).toContainText('1 / 1 today');
	await expect(mine).toContainText('1 / 500 this month');
	await expect(mine).toContainText('Daily limit reached · resumes');
	// Another one sends, so that is no alert.
	await expect(page.getByTestId('paused')).toHaveCount(0);
});

test('Add provider opens a sheet, refuses what is missing, and adds the provider', async ({
	page
}) => {
	const name = `Sheet ${tag()}`;
	const sheet = await openAdd(page);
	await sheet.getByRole('combobox', { name: 'Provider' }).selectOption('Mailgun · Email');
	await expect(sheet.getByLabel('Sending domain')).toBeVisible();
	await sheet.getByRole('button', { name: TITLE }).click();
	await expect(sheet.getByRole('alert')).toContainText('Check the fields with a message.');
	await expect(sheet.getByLabel('Name')).toBeFocused();
	for (const field of ['Name', 'API key', 'Sending domain', 'Messages a day'])
		await expect(sheet.getByLabel(field)).toHaveAttribute('aria-invalid', 'true');
	await expect(sheet.getByRole('combobox', { name: 'Provider' })).toHaveValue('email/mailgun');

	// Only a type that needs a key and a domain asks for them.
	await sheet.getByRole('combobox', { name: 'Provider' }).selectOption('Fake · Email');
	await expect(sheet.getByLabel('Sending domain')).toHaveCount(0);
	await expect(sheet.getByLabel('API key')).toHaveCount(0);
	await sheet.getByLabel('Name').fill(name);
	await sheet.getByLabel('Messages a month').fill('500');
	await sheet.getByRole('button', { name: TITLE }).click();
	await expect(sheet).toBeHidden();
	await expect(toast(page)).toContainText('Provider added');
	await expect(page).toHaveURL('/providers');
	await expect(row(page, name)).toContainText('500 a month');
	await expect(row(page, name)).toContainText('60 a minute');
});

test('a name that is in use is refused on its field, and the rest is kept', async ({ page }) => {
	const sheet = await openAdd(page);
	await sheet.getByRole('combobox', { name: 'Provider' }).selectOption('Fake · Email');
	await sheet.getByLabel('Name').fill('Fake');
	await sheet.getByLabel('Messages a day').fill('10');
	await sheet.getByRole('button', { name: TITLE }).click();
	await expect(sheet.getByRole('alert')).toContainText('Another provider has this name');
	await expect(sheet.getByLabel('Name')).toBeFocused();
	await expect(sheet.getByLabel('Messages a day')).toHaveValue('10');
});

test('the API’s own refusal of a value is told on its field', async ({ page }) => {
	const sheet = await openAdd(page);
	await sheet.getByRole('combobox', { name: 'Provider' }).selectOption('Mailgun · Email');
	await sheet.getByLabel('Name').fill(`Mailgun ${tag()}`);
	await sheet.getByLabel('API key').fill('not-a-real-key');
	await sheet.getByLabel('Sending domain').fill('not a domain');
	await expect(sheet.getByLabel('Region')).toHaveValue('us');
	await sheet.getByLabel('Region').selectOption('EU · api.eu.mailgun.net');
	await sheet.getByLabel('Messages a day').fill('10');
	await sheet.getByRole('button', { name: TITLE }).click();
	await expect(sheet.getByLabel('Sending domain')).toHaveAttribute('aria-invalid', 'true');
	await expect(sheet.getByRole('alert')).toContainText('such as mg.example.com');
	await expect(sheet.getByLabel('API key')).toHaveValue('not-a-real-key');
	await expect(sheet.getByLabel('Region')).toHaveValue('eu');
});

test('a disabled provider gets nothing, and Edit enables it again', async ({ page }) => {
	const name = `Edited ${tag()}`;
	await second(page, name);
	await page.goto('/providers');
	await page.waitForLoadState('networkidle');
	const edit = async (change: (sheet: ReturnType<Page['getByRole']>) => Promise<void>) => {
		await (await open(page, name)).getByRole('link', { name: `Edit ${name}` }).click();
		const sheet = page.getByRole('dialog', { name: `Edit ${name}` });
		await change(sheet);
		await sheet.getByRole('button', { name: 'Save changes' }).click();
		await expect(sheet).toBeHidden();
		await expect(toast(page)).toContainText('Provider changed');
	};
	await edit(async (sheet) => {
		await expect(sheet.getByLabel('Name')).toHaveValue(name);
		await sheet.getByRole('checkbox', { name: 'Enabled' }).uncheck();
		await sheet.getByLabel('Messages a day').fill('25');
	});
	await expect(row(page, name)).toContainText('Disabled');
	await expect(row(page, name)).toContainText('25 a day');
	const ids = await enqueue(recipients(tag(), 2));
	expect(await senders(page, ids)).toEqual(['Fake', 'Fake']);

	await page.goto('/providers');
	await page.waitForLoadState('networkidle');
	await edit((sheet) => sheet.getByRole('checkbox', { name: 'Enabled' }).check());
	await expect(row(page, name)).not.toContainText('Disabled');
});

test('Delete asks first; Cancel keeps the provider', async ({ page }) => {
	const name = `Deleted ${tag()}`;
	await second(page, name);
	await page.goto('/providers');
	await page.waitForLoadState('networkidle');
	const remove = async () =>
		(await open(page, name)).getByRole('button', { name: `Delete ${name}` }).click();
	const dialog = page.getByRole('alertdialog', { name: `Delete ${name}?` });
	await remove();
	await expect(dialog).toContainText('Its key is erased');
	await expect(dialog).not.toContainText('No other email provider');
	await dialog.getByRole('button', { name: 'Cancel' }).click();
	await expect(dialog).toBeHidden();
	await expect(row(page, name)).toHaveCount(1);
	await remove();
	await dialog.getByRole('button', { name: 'Delete' }).click();
	await expect(toast(page)).toContainText(`${name} deleted`);
	await expect(row(page, name)).toHaveCount(0);

	// The run's own provider is now the only one, and the question says what that means.
	await (await open(page, 'Fake')).getByRole('button', { name: 'Delete Fake' }).click();
	const last = page.getByRole('alertdialog', { name: 'Delete Fake?' });
	await expect(last).toContainText('messages are held until one is');
	await last.getByRole('button', { name: 'Cancel' }).click();
	await expect(row(page, 'Fake')).toHaveCount(1);
});

test('the probe names the providers it may go through', async ({ page }) => {
	const name = `Probed ${tag()}`;
	await second(page, name);
	await page.goto('/probe');
	await expect(page.getByText(/^Providers in turn: /)).toContainText(name);
	await expect(page.getByText(/^Providers in turn: /)).toContainText('Fake');
});

for (const theme of ['light', 'dark'] as const) {
	test.describe(`${theme} theme`, () => {
		test.use({ colorScheme: theme });
		test('the pages pass axe, the target floor and the width at every size', async ({ page }) => {
			const name = `Second provider with quite a long name ${tag()}`;
			await second(page, name, { per_month: '3000' });
			await page.goto('/providers');
			const edit = await (await open(page, name))
				.getByRole('link', { name: `Edit ${name}` })
				.getAttribute('href');
			for (const width of WIDTHS) {
				await page.setViewportSize(viewport(width));
				for (const [path, heading] of [
					['/providers', 'Providers'],
					['/providers/new', TITLE],
					[edit ?? '', `Edit ${name}`]
				]) {
					await page.goto(path);
					await expect(page.getByRole('heading', { level: 1, name: heading })).toBeVisible();
					if (path === '/providers') await open(page, name);
					const at = `${path} at ${width}`;
					expect((await new AxeBuilder({ page }).analyze()).violations, at).toEqual([]);
					expect(await floor(page, 'main'), at).toEqual({ small: [], tiny: [] });
					expect(await sideways(page), at).toBe(0);
				}
				await openAdd(page);
				expect((await new AxeBuilder({ page }).analyze()).violations, `sheet ${width}`).toEqual([]);
				expect(await floor(page, '[role="dialog"]'), `sheet ${width}`).toEqual({ small: [], tiny: [] });
			}
		});
	});
}

test.describe('without JavaScript', () => {
	test.use({ javaScriptEnabled: false });
	test('a provider is added, changed and deleted on pages of their own', async ({ page }) => {
		const name = `Plain ${tag()}`;
		await page.goto('/providers');
		await page.getByRole('main').getByRole('link', { name: TITLE }).click();
		await expect(page.getByRole('heading', { level: 1, name: TITLE })).toBeVisible();
		await page.getByRole('combobox', { name: 'Provider' }).selectOption('Fake · Email');
		await page.getByRole('button', { name: TITLE }).click();
		await expect(page.getByRole('alert')).toContainText('Check the fields with a message.');
		await expect(page.getByRole('combobox', { name: 'Provider' })).toHaveValue('email/fake');
		await page.getByLabel('Name').fill(name);
		await page.getByLabel('Messages a day').fill('10');
		await page.getByRole('button', { name: TITLE }).click();
		await expect(page.getByText('Provider added')).toBeVisible();

		await (await open(page, name)).getByRole('link', { name: `Edit ${name}` }).click();
		await page.getByLabel('Messages a day').fill('20');
		await page.getByRole('button', { name: 'Save changes' }).click();
		await expect(page.getByText('Provider changed')).toBeVisible();
		await expect(row(page, name)).toContainText('20 a day');

		await (await open(page, name)).getByRole('button', { name: `Delete ${name}` }).click();
		const confirm = page.getByRole('group', { name: `Delete ${name}?` });
		await expect(confirm).toContainText('Its key is erased');
		await confirm.getByRole('button', { name: 'Delete' }).click();
		await expect(page.getByText('Provider deleted')).toBeVisible();
		await expect(row(page, name)).toHaveCount(0);
	});
});

test.describe('somebody without the role', () => {
	test('has no entry for it, and the page and its forms refuse', async ({ browser, baseURL }) => {
		const context = await browser.newContext({ baseURL });
		const page = await context.newPage();
		await signIn(page, member);
		await expect(page.getByRole('link', { name: 'Providers', exact: true })).toHaveCount(0);
		await page.goto('/providers');
		await expect(page.getByText('Your account can sign in but cannot see the providers.')).toBeVisible();
		expect((await page.goto('/providers/new'))?.status()).toBe(403);
		const gone = await post(page, '/providers?/delete', { channel: 'email', id: 'fake', confirmed: 'yes' });
		expect(gone.status()).toBe(403);
		await context.close();
	});
});
