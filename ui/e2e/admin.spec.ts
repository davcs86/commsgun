// tenantkit: generated, do not edit
import { randomBytes } from 'node:crypto';
import { expect, test, type Page } from '@playwright/test';
import { adminSkipReason, linked, member, origin, personRole, ownAddress, person, signIn } from './env';

// One administrator at a time: the last test needs person to be the only one.
test.describe.configure({ mode: 'serial' });

const row = (page: Page, username: string) =>
	page
		.getByRole('row')
		.filter({ has: page.getByRole('rowheader', { name: username, exact: true }) });

const fresh = {
	username: `e2e-${randomBytes(4).toString('hex')}`,
	password: randomBytes(16).toString('hex')
};

async function editRole(page: Page, username: string, checked: boolean) {
	await page.getByRole('button', { name: `Edit roles for ${username}`, exact: true }).click();
	const dialog = page.getByRole('dialog', { name: `Roles for ${username}` });
	const box = dialog.getByRole('checkbox', { name: personRole, exact: true });
	await box.click();
	await (checked ? expect(box).toBeChecked() : expect(box).not.toBeChecked());
	await page.keyboard.press('Escape');
	await expect(dialog).toBeHidden();
}

test('an administrator creates, promotes, disables and enables a user', async ({ page, browser }) => {
	await signIn(page, person);
	const skip = await adminSkipReason(page);
	test.skip(skip !== undefined, skip);
	await page.goto('/');
	await page.getByRole('link', { name: 'Users', exact: true }).click();
	await expect(page).toHaveURL('/admin/users');
	await expect(row(page, person.username)).toContainText('Active');

	await page.getByRole('link', { name: 'Add user' }).click();
	const add = page.getByRole('dialog', { name: 'Add user' });
	await add.getByLabel('Username').fill(fresh.username);
	await add.getByLabel('Password', { exact: true }).fill(fresh.password);
	await add.getByLabel('Repeat the password').fill(fresh.password);
	await add.getByRole('button', { name: 'Create user' }).click();
	await expect(add).toBeHidden();
	const user = row(page, fresh.username);
	await expect(user).toContainText('Active');

	await editRole(page, fresh.username, true);
	await expect(user.getByText(personRole, { exact: true })).toBeVisible();

	await page.getByRole('button', { name: `Disable ${fresh.username}`, exact: true }).click();
	await expect(user).toContainText('Disabled');
	const elsewhere = await browser.newContext({
		baseURL: origin,
		extraHTTPHeaders: ownAddress('admin: a disabled user cannot sign in')
	});
	const other = await elsewhere.newPage();
	await other.goto('/login');
	await other.getByLabel('Username').fill(fresh.username);
	await other.getByLabel('Password').fill(fresh.password);
	await other.getByRole('button', { name: 'Sign in', exact: true }).click();
	await expect(other.getByText('The username or password is not right')).toBeVisible();
	await elsewhere.close();

	await page.getByRole('button', { name: `Enable ${fresh.username}`, exact: true }).click();
	await expect(user).toContainText('Active');
	await editRole(page, fresh.username, false);
	await expect(user.getByText(personRole, { exact: true })).toHaveCount(0);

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
		await plain.getByRole('button', { name: 'Create user' }).click();
	};
	await create(second.password, `${second.password}-x`);
	await expect(plain.getByText('The passwords do not match')).toBeVisible();
	await expect(plain.getByLabel('Username')).toHaveValue(second.username);
	await create('too-short', 'too-short');
	await expect(plain.getByText('Use at least 16 characters')).toBeVisible();
	await create(second.password, second.password);
	await expect(plain).toHaveURL('/admin/users');
	const plainUser = row(plain, second.username);
	await expect(plainUser).toContainText('Active');

	const next = randomBytes(16).toString('hex');
	await plain.getByRole('link', { name: `Reset password for ${second.username}`, exact: true }).click();
	await expect(plain).toHaveURL(/\/admin\/users\/[^/]+\/password$/);
	await expect(plain.getByRole('heading', { level: 1, name: `Reset password for ${second.username}` })).toBeVisible();
	await plain.getByLabel('New password', { exact: true }).fill(next);
	await plain.getByLabel('Repeat the new password').fill(`${next}-x`);
	await plain.getByRole('button', { name: 'Set password' }).click();
	await expect(plain.getByText('The passwords do not match')).toBeVisible();
	await plain.getByLabel('New password', { exact: true }).fill(next);
	await plain.getByLabel('Repeat the new password').fill(next);
	await plain.getByRole('button', { name: 'Set password' }).click();
	await expect(plain).toHaveURL('/admin/users');
	const reset = await browser.newContext({
		baseURL: origin,
		extraHTTPHeaders: ownAddress('admin: a reset password signs in')
	});
	await signIn(await reset.newPage(), { username: second.username, password: next });
	await reset.close();

	await plain.getByRole('button', { name: `Disable ${second.username}`, exact: true }).click();
	await expect(plainUser).toContainText('Disabled');
	await expect(plain.getByRole('status').filter({ hasText: `${second.username} disabled.` })).toBeVisible();
	await plain.getByRole('button', { name: 'Undo', exact: true }).click();
	await expect(plainUser).toContainText('Active');
	await plain.getByRole('button', { name: `Disable ${second.username}`, exact: true }).click();
	await expect(plainUser).toContainText('Disabled');
	await plain.getByRole('button', { name: `Enable ${second.username}`, exact: true }).click();
	await expect(plainUser).toContainText('Active');
	await expect(plain.getByRole('status').filter({ hasText: `${second.username} enabled.` })).toBeVisible();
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
	await page.waitForLoadState('networkidle');
	const user = row(page, linked.withJs);
	await page.getByRole('link', { name: `Change single sign-on for ${linked.withJs}`, exact: true }).click();
	const sheet = page.getByRole('dialog', { name: `Change single sign-on for ${linked.withJs}` });
	await sheet.getByLabel('New subject').fill(linked.viewed.subject);
	await sheet.getByRole('button', { name: 'Change single sign-on', exact: true }).click();
	await expect(sheet.getByRole('alert')).toHaveText(taken);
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
	await expect(page.getByText(`Single sign-on unlinked for ${linked.withJs}.`)).toBeVisible();
	await expect(user.getByRole('button', { name: /^Unlink single sign-on/ })).toHaveCount(0);
	await expect(user.getByRole('link', { name: /^Change single sign-on/ })).toHaveCount(0);

	// The same without JavaScript: Change single sign-on is a page, and Unlink asks on the users page.
	const plainContext = await browser.newContext({ baseURL: origin, javaScriptEnabled: false });
	const plain = await plainContext.newPage();
	await signIn(plain, person);
	await plain.goto('/admin/users');
	await plain.getByRole('link', { name: `Change single sign-on for ${linked.withoutJs}`, exact: true }).click();
	await expect(plain).toHaveURL(/\/admin\/users\/[^/]+\/relink$/);
	await expect(
		plain.getByRole('heading', { level: 1, name: `Change single sign-on for ${linked.withoutJs}` })
	).toBeVisible();
	const change = plain.getByRole('button', { name: 'Change single sign-on', exact: true });
	await change.click();
	await expect(plain.getByText('Enter the new subject')).toBeVisible();
	await plain.getByLabel('New subject').fill(linked.viewed.subject);
	await change.click();
	await expect(plain.getByText(taken)).toBeVisible();
	await expect(plain.getByLabel('New subject')).toHaveValue(linked.viewed.subject);
	await plain.getByLabel('New subject').fill(subject());
	await change.click();
	await expect(plain).toHaveURL('/admin/users');

	const plainUser = row(plain, linked.withoutJs);
	await plainUser.getByRole('button', { name: `Unlink single sign-on for ${linked.withoutJs}`, exact: true }).click();
	const ask = plain.getByRole('group', { name: `Unlink single sign-on for ${linked.withoutJs}?` });
	await expect(ask).toContainText('can no longer sign in with single sign-on');
	await ask.getByRole('button', { name: 'Unlink', exact: true }).click();
	await expect(
		plain.getByRole('status').filter({ hasText: `Single sign-on unlinked for ${linked.withoutJs}.` })
	).toBeVisible();
	await expect(plainUser.getByRole('button', { name: /^Unlink single sign-on/ })).toHaveCount(0);
	await plainContext.close();
});

test('disabling the last administrator shows the lock-out and changes nothing', async ({ page, browser }) => {
	await signIn(page, person);
	const skip = await adminSkipReason(page);
	test.skip(skip !== undefined, skip);
	await page.goto('/admin/users');
	await page.getByRole('button', { name: `Disable ${person.username}`, exact: true }).click();
	await expect(page.getByRole('alert')).toHaveText(/would leave no one able to manage users/);
	await page.reload();
	await expect(row(page, person.username)).toContainText('Active');

	// The same without JavaScript: the form posts and the page shows the lock-out.
	const plainContext = await browser.newContext({ baseURL: origin, javaScriptEnabled: false });
	const plain = await plainContext.newPage();
	await signIn(plain, person);
	await plain.goto('/admin/users');
	await plain.getByRole('button', { name: `Disable ${person.username}`, exact: true }).click();
	await expect(plain.getByRole('alert')).toHaveText(/would leave no one able to manage users/);
	await plain.goto('/admin/users');
	await expect(row(plain, person.username)).toContainText('Active');
	await plainContext.close();
});
