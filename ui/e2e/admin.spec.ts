// tenantkit: generated, do not edit
import { randomBytes } from 'node:crypto';
import { expect, test, type Locator, type Page } from '@playwright/test';
import { adminSkipReason, endSession, linked, member, origin, personRole, ownAddress, openUserRow, person, signIn, signInUnder, userRow } from './env';

// One administrator at a time: the last test needs person to be the only one.
test.describe.configure({ mode: 'serial' });

/** Only a disabled user has a status on their row. */
const disabled = (row: Locator) => row.getByText('Disabled', { exact: true });

const fresh = {
	username: `e2e-${randomBytes(4).toString('hex')}`,
	password: randomBytes(16).toString('hex')
};

async function editRole(page: Page, username: string, checked: boolean) {
	await openUserRow(page, username);
	await page.getByRole('button', { name: `Edit roles for ${username}`, exact: true }).click();
	const dialog = page.getByRole('dialog', { name: `Roles for ${username}` });
	const box = dialog.getByRole('checkbox', { name: personRole, exact: true });
	await box.click();
	await (checked ? expect(box).toBeChecked() : expect(box).not.toBeChecked());
	await page.keyboard.press('Escape');
	await expect(dialog).toBeHidden();
}

/** Holds the answer to a form's post until the returned function is called, as a slow connection does. */
async function holdAnswer(page: Page, action: string): Promise<() => void> {
	let release = () => {};
	const held = new Promise<void>((resolve) => (release = resolve));
	await page.route(action, async (route) => {
		const response = await route.fetch();
		await held;
		await route.fulfill({ response });
	});
	return release;
}

test('an answer that comes late moves nobody, and what was typed meanwhile stays', async ({ page }) => {
	await signIn(page, person);
	const skip = await adminSkipReason(page);
	test.skip(skip !== undefined, skip);
	const fill = async (username: string) => {
		await page.goto('/admin/users/new');
		await page.waitForLoadState('networkidle');
		await page.getByLabel('Username').fill(username);
		await page.getByLabel('Password', { exact: true }).fill(fresh.password);
		await page.getByLabel('Repeat the password').fill(fresh.password);
	};
	const add = page.getByRole('button', { name: 'Add user' });
	const action = '**/admin/users/new?/create*';
	let added = '';

	// The person leaves the page while the user is being added: the redirect to the list does not take them back.
	// Then the same with the page they go to still on its way when the answer comes.
	for (const underWay of [false, true]) {
		const username = `e2e-${randomBytes(4).toString('hex')}`;
		await fill(username);
		const release = await holdAnswer(page, action);
		const answered = page.waitForResponse(action);
		await add.click();
		await expect(add).toHaveAttribute('aria-busy', 'true');
		const arrive = underWay ? await holdAnswer(page, '**/account/__data.json*') : () => {};
		await page.getByRole('link', { name: 'Account', exact: true }).click();
		if (!underWay) await expect(page).toHaveURL('/account');
		release();
		await (await answered).finished();
		if (underWay) await page.waitForTimeout(300);
		arrive();
		await expect(page.getByText('User added')).toBeVisible();
		await expect(page).toHaveURL('/account');
		await expect(page.getByRole('heading', { level: 1, name: 'Account' })).toBeVisible();
		await page.unrouteAll({ behavior: 'wait' });
		await page.goto('/admin/users');
		await expect(userRow(page, username)).toBeVisible();
		added = username;
	}

	// An action of the page itself: what became of it is said on the page they are on, and so is an Undo tapped there.
	const disable = await holdAnswer(page, '**/admin/users?/disable*');
	await openUserRow(page, added);
	await page.getByRole('button', { name: `Disable ${added}`, exact: true }).click();
	await page.getByRole('link', { name: 'Account', exact: true }).click();
	await expect(page).toHaveURL('/account');
	disable();
	await expect(page.getByText(`${added} disabled`)).toBeVisible();
	await page.route('**/admin/users?/enable*', (route) =>
		route.fulfill({ status: 500, json: { type: 'error', error: { status: 500, message: '' } } })
	);
	await page.getByRole('button', { name: 'Undo' }).click();
	await expect(page.getByRole('alert')).toContainText('Something went wrong on our side. Try again in a moment.');
	await expect(page).toHaveURL('/account');
	await page.unrouteAll({ behavior: 'wait' });

	// A field's own words need the field, so a refusal is told without them.
	const wrong = '[{"errors":1},{"current":2},"The current password is wrong"]';
	for (const [json, said] of [
		[{ type: 'failure', status: 400, data: wrong }, 'What you entered was not accepted. Open the form and try again.'],
		[{ type: 'success', status: 200, data: '[{"saved":1},true]' }, 'Password changed']
	] as const) {
		let release = () => {};
		const held = new Promise<void>((resolve) => (release = resolve));
		await page.route(/\/account(\?.*)?$/, async (route) => {
			if (route.request().method() !== 'POST') return route.fallback();
			await held;
			await route.fulfill({ json });
		});
		// Not by its link: a navigation that ends while a field is filled takes the focus, and the text, from it.
		await page.goto('/account');
		await page.waitForLoadState('networkidle');
		await page.getByLabel('Current password').fill(fresh.password);
		await page.getByLabel('New password', { exact: true }).fill(fresh.password);
		await page.getByLabel('Repeat the new password').fill(fresh.password);
		await page.getByRole('button', { name: 'Change password' }).click();
		await page.getByRole('link', { name: 'Users', exact: true }).click();
		await expect(page).toHaveURL('/admin/users');
		release();
		await expect(page.getByText(said)).toBeVisible();
		await expect(page).toHaveURL('/admin/users');
		await page.unrouteAll({ behavior: 'wait' });
	}

	// A refusal brings the values that were sent, and the person has typed on.
	await fill(person.username);
	const release = await holdAnswer(page, action);
	await add.click();
	await expect(add).toHaveAttribute('aria-busy', 'true');
	await page.getByLabel('Username').fill('typed-meanwhile');
	release();
	await expect(page.getByRole('alert').first()).toBeVisible();
	await expect(add).not.toHaveAttribute('aria-busy');
	await expect(page.getByLabel('Username')).toHaveValue('typed-meanwhile');
	// The page has the typed name, not only its field.
	await page.unrouteAll({ behavior: 'wait' });
	await page.getByLabel('Repeat the password').fill('another');
	await add.click();
	await expect(page.getByLabel('Repeat the password')).toHaveAttribute('aria-invalid', 'true');
	await expect(page.getByLabel('Username')).toHaveValue('typed-meanwhile');
});

test('a stored save whose list cannot be loaded keeps the list and its toast', async ({ page }) => {
	const username = `e2e-${randomBytes(4).toString('hex')}`;
	await signIn(page, person);
	const skip = await adminSkipReason(page);
	test.skip(skip !== undefined, skip);
	await page.goto('/admin/users');
	await page.waitForLoadState('networkidle');
	await page.getByRole('link', { name: 'Add user', exact: true }).click();
	const sheet = page.getByRole('dialog', { name: 'Add user' });
	await sheet.getByLabel('Username').fill(username);
	await sheet.getByLabel('Password', { exact: true }).fill(fresh.password);
	await sheet.getByLabel('Repeat the password').fill(fresh.password);
	const list = '**/admin/users/__data.json*';
	await page.route(list, (route) => route.fulfill({ status: 502, body: '<h1>Bad Gateway</h1>' }));
	const asked = page.waitForResponse(list);
	await sheet.getByRole('button', { name: 'Add user' }).click();
	expect((await asked).status()).toBe(502);
	await expect(sheet).toBeHidden();
	await expect(page.getByText('User added')).toBeVisible();
	await expect(page.getByRole('heading', { level: 1, name: 'Users' })).toBeVisible();
	await expect(userRow(page, username)).toHaveCount(0);
	await page.unroute(list);
	await expect(userRow(page, username)).toBeVisible({ timeout: 15_000 });
});

test('a sheet asks the server each time it opens, also while the list still loads after a save', async ({ page }) => {
	const username = `e2e-${randomBytes(4).toString('hex')}`;
	await signIn(page, person);
	const skip = await adminSkipReason(page);
	test.skip(skip !== undefined, skip);
	await page.goto('/admin/users');
	await page.waitForLoadState('networkidle');
	// Each answer of the form's page names a role after its number.
	let answers = 0;
	await page.route('**/admin/users/new/__data.json*', async (route) => {
		const response = await route.fetch();
		const body = (await response.text()).replaceAll(`"${personRole}"`, `"answer-${++answers}"`);
		await route.fulfill({ response, body });
	});
	const sheet = page.getByRole('dialog', { name: 'Add user' });
	const shown = async () =>
		Math.max(0, ...(await sheet.getByText(/^answer-\d+$/).allTextContents()).map((text) => +text.replace(/\D/g, '')));
	const opens = async () => {
		const before = answers;
		await page.getByRole('link', { name: 'Add user', exact: true }).click();
		// Not the next one: an app whose app.html loads a link's data on hover has asked once more.
		await expect.poll(shown).toBeGreaterThan(before);
	};
	const closes = async () => {
		await page.keyboard.press('Escape');
		await expect(sheet).toBeHidden();
	};
	await opens();
	await closes();
	await opens();
	await sheet.getByLabel('Username').fill(username);
	await sheet.getByLabel('Password', { exact: true }).fill(fresh.password);
	await sheet.getByLabel('Repeat the password').fill(fresh.password);

	// The list's load begins after the save, and is held with every request for the list that follows.
	let release = () => {};
	const held = new Promise<void>((resolve) => (release = resolve));
	let loads = false;
	await page.route('**/admin/users/__data.json*', async (route) => {
		loads ||= route.request().url().includes('x-sveltekit-invalidated');
		if (loads) await held;
		await route.continue().catch(() => {});
	});
	await sheet.getByRole('button', { name: 'Add user' }).click();
	await expect.poll(() => loads).toBe(true);
	for (let i = 0; i < 2; i++) {
		await opens();
		await closes();
	}
	release();
	await expect(userRow(page, username)).toBeVisible({ timeout: 15_000 });
});

test('a list whose load fails right after its data came is back by itself', async ({ page }) => {
	const username = `e2e-${randomBytes(4).toString('hex')}`;
	await signIn(page, person);
	const skip = await adminSkipReason(page);
	test.skip(skip !== undefined, skip);
	await page.goto('/admin/users');
	await page.waitForLoadState('networkidle');
	let failed = 0;
	await page.route('**/admin/users/__data.json?*x-sveltekit-invalidated*', (route) =>
		failed++ ? route.continue() : route.fulfill({ status: 503, contentType: 'text/html', body: 'x' })
	);
	await page.getByRole('link', { name: 'Add user', exact: true }).click();
	const sheet = page.getByRole('dialog', { name: 'Add user' });
	await sheet.getByLabel('Username').fill(username);
	await sheet.getByLabel('Password', { exact: true }).fill(fresh.password);
	await sheet.getByLabel('Repeat the password').fill(fresh.password);
	await sheet.getByRole('button', { name: 'Add user' }).click();
	await expect(userRow(page, username)).toBeVisible({ timeout: 20_000 });
	expect(failed).toBe(2);
});

test('a refusal about no field is the one alert, in view on a phone on its side, and drawn without JavaScript', async ({
	page,
	browser
}) => {
	await page.setViewportSize({ width: 844, height: 390 });
	await signIn(page, person);
	const skip = await adminSkipReason(page);
	test.skip(skip !== undefined, skip);
	await page.goto('/admin/users');
	await page.waitForLoadState('networkidle');
	await page.getByRole('link', { name: 'Add user', exact: true }).click();
	const sheet = page.getByRole('dialog', { name: 'Add user' });
	const save = sheet.getByRole('button', { name: 'Add user' });
	await save.click();
	await expect(sheet.getByRole('alert')).toContainText('Check the fields with a message.');
	await sheet.getByLabel('Username').fill(`e2e-${randomBytes(4).toString('hex')}`);
	await sheet.getByLabel('Password', { exact: true }).fill(fresh.password);
	await sheet.getByLabel('Repeat the password').fill(fresh.password);
	const message = 'You do not have access to this';
	await page.route('**/admin/users/new?/create*', (route) =>
		route.fulfill({
			json: { type: 'failure', status: 403, data: JSON.stringify([{ action: 1, message: 2 }, 'create', message]) }
		})
	);
	await save.click();
	await expect(sheet.getByRole('alert')).toHaveText(`Couldn’t save. ${message}`);
	await expect(sheet.getByRole('alert')).toBeInViewport({ ratio: 1 });
	await expect(save).toBeFocused();

	const plain = await browser.newContext({
		baseURL: origin,
		storageState: await page.context().storageState(),
		javaScriptEnabled: false
	});
	const form = await plain.newPage();
	await form.goto('/admin/users/new');
	await form.getByLabel('Username').fill('not a username');
	await form.getByLabel('Password', { exact: true }).fill(fresh.password);
	await form.getByLabel('Repeat the password').fill(fresh.password);
	await form.getByRole('button', { name: 'Add user' }).click();
	await expect(form.getByRole('alert')).toHaveText('The request is not valid');
	// A problem of a field stands under the field, and the alert leads to it.
	await form.goto('/admin/users');
	await openUserRow(form, member.username);
	await form.getByRole('link', { name: `Reset password for ${member.username}`, exact: true }).click();
	await form.getByLabel('New password', { exact: true }).fill(fresh.password);
	await form.getByLabel('Repeat the password').fill(`${fresh.password}-x`);
	await form.getByRole('button', { name: 'Reset password' }).click();
	await expect(form.getByLabel('Repeat the password')).toHaveAccessibleDescription('The passwords do not match');
	await expect(form.getByRole('alert').getByRole('link', { name: 'The passwords do not match' })).toBeVisible();
	await plain.close();
});

test('a page about another user is saved for the administrator who opened it, and for nobody else', async ({ page }) => {
	const username = `e2e-${randomBytes(4).toString('hex')}`;
	const fillPasswords = async () => {
		for (const field of await page.locator('input[type=password]').all()) await field.fill(fresh.password);
	};
	await signIn(page, person);
	const skip = await adminSkipReason(page);
	test.skip(skip !== undefined, skip);
	await page.goto('/admin/users/new');
	await page.waitForLoadState('networkidle');
	await page.getByLabel('Username').fill(username);
	await fillPasswords();
	await page.getByRole('button', { name: 'Add user' }).click();
	await expect(page).toHaveURL('/admin/users');
	await openUserRow(page, username);
	const reset = page.getByRole('link', { name: `Reset password for ${username}`, exact: true });
	await page.goto((await reset.getAttribute('href'))!);
	await page.waitForLoadState('networkidle');

	// The page's own data names the other user; who is signed in is another matter.
	await fillPasswords();
	await endSession(page);
	const save = page.getByRole('button', { name: 'Reset password' });
	await save.click();
	await expect(page.getByRole('alert')).toContainText('You’ve been signed out, so this wasn’t saved.');
	await signInUnder(page, person);
	await save.click();
	await expect(page).toHaveURL('/admin/users');
	await expect(page.getByText(`Password reset for ${username}`)).toBeVisible();

	// An action of the page asks the same.
	await signInUnder(page, member);
	await openUserRow(page, username);
	await page.getByRole('button', { name: `Disable ${username}`, exact: true }).click();
	await expect(userRow(page, username).getByRole('alert')).toContainText('Someone else is signed in on this device.');
	await expect(disabled(userRow(page, username))).toHaveCount(0);
});

test('an administrator creates, promotes, disables and enables a user', async ({ page, browser }) => {
	await signIn(page, person);
	const skip = await adminSkipReason(page);
	test.skip(skip !== undefined, skip);
	await page.goto('/');
	await page.getByRole('link', { name: 'Users', exact: true }).click();
	await expect(page).toHaveURL('/admin/users');
	await expect(userRow(page, person.username)).toContainText(personRole);
	await expect(disabled(userRow(page, person.username))).toHaveCount(0);

	await page.getByRole('link', { name: 'Add user' }).click();
	const add = page.getByRole('dialog', { name: 'Add user' });
	await add.getByLabel('Username').fill(fresh.username);
	await add.getByLabel('Password', { exact: true }).fill(fresh.password);
	await add.getByLabel('Repeat the password').fill(fresh.password);
	await add.getByRole('button', { name: 'Add user' }).click();
	await expect(add).toBeHidden();
	const user = userRow(page, fresh.username);
	await expect(user).toContainText('No roles');

	await editRole(page, fresh.username, true);
	await expect(user.getByText(personRole, { exact: true })).toBeVisible();

	// The row stays open through its own changes.
	await page.getByRole('button', { name: `Disable ${fresh.username}`, exact: true }).click();
	await expect(disabled(user)).toBeVisible();
	const elsewhere = await browser.newContext({
		baseURL: origin,
		extraHTTPHeaders: ownAddress('admin: a disabled user cannot sign in')
	});
	const other = await elsewhere.newPage();
	await other.goto('/login');
	await other.getByLabel('Username').fill(fresh.username);
	await other.getByLabel('Password').fill(fresh.password);
	await other.getByRole('button', { name: 'Sign in', exact: true }).click();
	await expect(other.getByText('Incorrect username or password')).toBeVisible();
	await elsewhere.close();

	const enable = page.getByRole('button', { name: `Enable ${fresh.username}`, exact: true });
	const disable = page.getByRole('button', { name: `Disable ${fresh.username}`, exact: true });
	await expect(enable).toBeFocused();
	await enable.click();
	await expect(disabled(user)).toHaveCount(0);
	await expect(disable).toBeFocused();
	// The toast before it can still be leaving.
	const toast = page.getByRole('listitem').filter({ hasText: `${fresh.username} enabled` });
	await toast.getByRole('button', { name: 'Undo' }).click();
	await expect(disabled(user)).toBeVisible();
	await expect(enable).toBeFocused();
	await enable.click();
	await expect(disabled(user)).toHaveCount(0);
	await editRole(page, fresh.username, false);
	await expect(user.getByText(personRole, { exact: true })).toHaveCount(0);

	// A page of its own, as in a new tab: its redirect goes to the list, and a toast says what was saved.
	const link = page.getByRole('link', { name: `Reset password for ${fresh.username}`, exact: true });
	await page.goto((await link.getAttribute('href'))!);
	await page.waitForLoadState('networkidle');
	await page.getByLabel('New password', { exact: true }).fill(fresh.password);
	await page.getByLabel('Repeat the password').fill(fresh.password);
	await page.getByRole('button', { name: 'Reset password', exact: true }).click();
	await expect(page).toHaveURL('/admin/users');
	await expect(page.getByText(`Password reset for ${fresh.username}`)).toBeVisible();

	// The same without JavaScript: Add user and Reset password are pages, Disable and Enable post their forms, and
	// each refusal comes back on the page.
	const plainContext = await browser.newContext({
		baseURL: origin,
		javaScriptEnabled: false,
		extraHTTPHeaders: ownAddress('admin: without JavaScript')
	});
	const plain = await plainContext.newPage();
	const second = {
		username: `e2e-${randomBytes(4).toString('hex')}`,
		password: randomBytes(16).toString('hex')
	};
	await signIn(plain, person);
	await plain.goto('/admin/users');
	await plain.getByRole('link', { name: 'Add user' }).click();
	await expect(plain).toHaveURL('/admin/users/new');
	const create = async (password: string, repeat: string) => {
		await plain.getByLabel('Username').fill(second.username);
		await plain.getByLabel('Password', { exact: true }).fill(password);
		await plain.getByLabel('Repeat the password').fill(repeat);
		await plain.getByRole('button', { name: 'Add user' }).click();
	};
	await create(second.password, `${second.password}-x`);
	await expect(plain.getByLabel('Repeat the password')).toHaveAccessibleDescription(
		'The passwords do not match'
	);
	await expect(plain.getByLabel('Username')).toHaveValue(second.username);
	await create('too-short', 'too-short');
	await expect(plain.getByLabel('Password', { exact: true })).toHaveAccessibleDescription(
		'Use at least 16 characters'
	);
	await create(second.password, second.password);
	await expect(plain).toHaveURL('/admin/users?saved=added');
	await expect(plain.getByRole('status')).toHaveText('User added');
	const plainUser = userRow(plain, second.username);
	await expect(plainUser).toHaveCount(1);

	// A blank form is refused in every field at once, and a username in use under Username.
	await plain.goto('/admin/users/new');
	await plain.getByRole('button', { name: 'Add user' }).click();
	await expect(plain.getByLabel('Username')).toHaveAccessibleDescription('Enter a username');
	await expect(plain.getByLabel('Password', { exact: true })).toHaveAccessibleDescription(
		'Use at least 16 characters'
	);
	await create(second.password, second.password);
	await expect(plain.getByLabel('Username')).toHaveAccessibleDescription('That username is already taken');
	await plain.goto('/admin/users');

	const next = randomBytes(16).toString('hex');
	await openUserRow(plain, second.username);
	await plain.getByRole('link', { name: `Reset password for ${second.username}`, exact: true }).click();
	await expect(plain).toHaveURL(/\/admin\/users\/[^/]+\/password$/);
	await expect(plain.getByRole('heading', { level: 1, name: `Reset password for ${second.username}` })).toBeVisible();
	// Every problem at once, each under its field, and the summary's link to each.
	await plain.getByLabel('New password', { exact: true }).fill('too-short');
	await plain.getByLabel('Repeat the password').fill('other');
	await plain.getByRole('button', { name: 'Reset password', exact: true }).click();
	for (const [label, message] of [
		['New password', 'Use at least 16 characters'],
		['Repeat the password', 'The passwords do not match']
	]) {
		await expect(plain.getByLabel(label, { exact: true })).toHaveAccessibleDescription(message);
		await expect(plain.getByRole('alert').getByRole('link', { name: message })).toBeVisible();
	}
	await plain.getByLabel('New password', { exact: true }).fill(next);
	await plain.getByLabel('Repeat the password').fill(next);
	await plain.getByRole('button', { name: 'Reset password', exact: true }).click();
	await expect(plain).toHaveURL('/admin/users?saved=reset');
	await expect(plain.getByRole('status')).toHaveText('Password reset');
	const reset = await browser.newContext({
		baseURL: origin,
		extraHTTPHeaders: ownAddress('admin: a reset password signs in')
	});
	await signIn(await reset.newPage(), { username: second.username, password: next });
	await reset.close();

	await openUserRow(plain, second.username);
	await plain.getByRole('button', { name: `Disable ${second.username}`, exact: true }).click();
	await expect(disabled(plainUser)).toBeVisible();
	await expect(plain.getByRole('status').filter({ hasText: `${second.username} disabled` })).toBeVisible();
	await plain.getByRole('button', { name: 'Undo', exact: true }).click();
	await expect(disabled(plainUser)).toHaveCount(0);
	await openUserRow(plain, second.username);
	await plain.getByRole('button', { name: `Disable ${second.username}`, exact: true }).click();
	await expect(disabled(plainUser)).toBeVisible();
	await openUserRow(plain, second.username);
	await plain.getByRole('button', { name: `Enable ${second.username}`, exact: true }).click();
	await expect(disabled(plainUser)).toHaveCount(0);
	await expect(plain.getByRole('status').filter({ hasText: `${second.username} enabled` })).toBeVisible();
	await plainContext.close();
});

test('without the permission there is no admin navigation and the pages answer 403', async ({
	page
}) => {
	await signIn(page, member);
	await expect(page.getByRole('link', { name: 'Account', exact: true })).toBeVisible();
	await expect(page.getByRole('link', { name: 'Users', exact: true })).toHaveCount(0);
	await expect(page.getByRole('link', { name: 'Roles', exact: true })).toHaveCount(0);
	for (const path of ['/admin/users', '/admin/roles']) {
		expect((await page.goto(path))?.status()).toBe(403);
	}
});

test('the users page says where people are added only when it cannot add them', async ({ page }) => {
	await signIn(page, person);
	const skip = await adminSkipReason(page);
	test.skip(skip !== undefined, skip);
	await page.goto('/admin/users');
	await expect(page.getByRole('heading', { level: 1, name: 'Users' })).toBeVisible();
	const note = page.getByText('People are added in the directory');
	// Passwords are offered (AUTH_MODE local or both): Add user, and no sentence.
	await expect(page.getByRole('link', { name: 'Add user' })).toBeVisible();
	await expect(note).toHaveCount(0);
});

test('an administrator changes and unlinks a user\'s single sign-on, with JavaScript and without', async ({
	page,
	browser
}) => {
	await signIn(page, person);
	const skip = await adminSkipReason(page);
	test.skip(skip !== undefined, skip);
	const subject = () => `sub-${randomBytes(6).toString('hex')}`;
	const taken = 'Another user already signs in with that subject';

	// Change single sign-on opens its page in a sheet; a subject another user holds is refused there, keeping it.
	await page.goto('/admin/users');
	const user = await openUserRow(page, linked.withJs);
	await page.getByRole('link', { name: `Change single sign-on for ${linked.withJs}`, exact: true }).click();
	const sheet = page.getByRole('dialog', { name: `Change single sign-on for ${linked.withJs}` });
	await sheet.getByLabel('New subject').fill(linked.viewed.subject);
	await sheet.getByRole('button', { name: 'Change single sign-on', exact: true }).click();
	const about = new RegExp(`${taken}$`);
	await expect(sheet.getByLabel('New subject')).toHaveAccessibleDescription(about);
	await expect(sheet.getByLabel('New subject')).toBeFocused();
	await expect(sheet.getByLabel('New subject')).toHaveValue(linked.viewed.subject);
	await sheet.getByLabel('New subject').fill(subject());
	await sheet.getByRole('button', { name: 'Change single sign-on', exact: true }).click();
	await expect(sheet).toBeHidden();
	await expect(page.getByText(`Single sign-on changed for ${linked.withJs}`)).toBeVisible();

	// Unlink asks first, in an alert dialog; then the user no longer signs in with single sign-on.
	await user.getByRole('button', { name: `Unlink single sign-on for ${linked.withJs}`, exact: true }).click();
	const confirm = page.getByRole('alertdialog', { name: `Unlink single sign-on for ${linked.withJs}?` });
	await expect(confirm).toContainText('can no longer sign in with single sign-on');
	await confirm.getByRole('button', { name: 'Unlink', exact: true }).click();
	await expect(confirm).toBeHidden();
	await expect(page.getByText(`Single sign-on unlinked for ${linked.withJs}`)).toBeVisible();
	await expect(user.getByRole('button', { name: /^Unlink single sign-on/ })).toHaveCount(0);
	await expect(user.getByRole('link', { name: /^Change single sign-on/ })).toHaveCount(0);

	// The same without JavaScript: Change single sign-on is a page, and Unlink asks on the users page.
	const plainContext = await browser.newContext({ baseURL: origin, javaScriptEnabled: false });
	const plain = await plainContext.newPage();
	await signIn(plain, person);
	await plain.goto('/admin/users');
	await openUserRow(plain, linked.withoutJs);
	await plain.getByRole('link', { name: `Change single sign-on for ${linked.withoutJs}`, exact: true }).click();
	await expect(plain).toHaveURL(/\/admin\/users\/[^/]+\/relink$/);
	await expect(
		plain.getByRole('heading', { level: 1, name: `Change single sign-on for ${linked.withoutJs}` })
	).toBeVisible();
	const change = plain.getByRole('button', { name: 'Change single sign-on', exact: true });
	await change.click();
	await expect(plain.getByLabel('New subject')).toHaveAccessibleDescription(/Enter the new subject$/);
	await plain.getByLabel('New subject').fill(linked.viewed.subject);
	await change.click();
	await expect(plain.getByLabel('New subject')).toHaveAccessibleDescription(about);
	await expect(plain.getByLabel('New subject')).toHaveValue(linked.viewed.subject);
	await plain.getByLabel('New subject').fill(subject());
	await change.click();
	await expect(plain).toHaveURL('/admin/users?saved=relinked');
	await expect(plain.getByRole('status')).toHaveText('Single sign-on changed');

	const plainUser = await openUserRow(plain, linked.withoutJs);
	await plainUser.getByRole('button', { name: `Unlink single sign-on for ${linked.withoutJs}`, exact: true }).click();
	const ask = plain.getByRole('group', { name: `Unlink single sign-on for ${linked.withoutJs}?` });
	await expect(ask).toContainText('can no longer sign in with single sign-on');
	await ask.getByRole('button', { name: 'Unlink', exact: true }).click();
	await expect(
		plain.getByRole('status').filter({ hasText: `Single sign-on unlinked for ${linked.withoutJs}` })
	).toBeVisible();
	await expect(plainUser.getByRole('button', { name: /^Unlink single sign-on/ })).toHaveCount(0);
	await plainContext.close();
});

test('disabling the last administrator shows the lock-out and changes nothing', async ({ page, browser }) => {
	await signIn(page, person);
	const skip = await adminSkipReason(page);
	test.skip(skip !== undefined, skip);
	await page.goto('/admin/users');
	// Said in the row it is about, in view.
	const user = await openUserRow(page, person.username);
	await page.getByRole('button', { name: `Disable ${person.username}`, exact: true }).click();
	await expect(user.getByRole('alert')).toHaveText(/would leave no one able to manage users/);
	await expect(user.getByRole('alert')).toBeInViewport({ ratio: 1 });
	await expect(page.getByRole('button', { name: `Disable ${person.username}`, exact: true })).toBeFocused();
	await page.reload();
	await expect(disabled(userRow(page, person.username))).toHaveCount(0);

	// The same without JavaScript: the form posts and the page comes back with that row open.
	const plainContext = await browser.newContext({ baseURL: origin, javaScriptEnabled: false });
	const plain = await plainContext.newPage();
	await signIn(plain, person);
	await plain.goto('/admin/users');
	const plainUser = await openUserRow(plain, person.username);
	await plain.getByRole('button', { name: `Disable ${person.username}`, exact: true }).click();
	await expect(plainUser.getByRole('alert')).toBeVisible();
	await expect(plainUser.getByRole('alert')).toHaveText(/would leave no one able to manage users/);
	await plain.goto('/admin/users');
	await expect(disabled(plainUser)).toHaveCount(0);
	await plainContext.close();
});
