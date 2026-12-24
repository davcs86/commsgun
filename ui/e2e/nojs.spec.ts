// tenantkit: generated, do not edit
import { expect, test, type Page } from '@playwright/test';
import {
	atProvider,
	member,
	endSession,
	expectHome,
	expectSignedInAs,
	ownAddress,
	person,
	sessionCookie,
	signIn,
	ssoPerson
} from './env';

// The no-js project runs this file with JavaScript off (playwright.config.ts): every kit form posts and its page
// answers, with the refusals the page gives with JavaScript. Adding, resetting, disabling and enabling a user, the
// lock-out and access tokens are tested this way in admin.spec.ts and tokens.spec.ts, beside the same flows with
// JavaScript, so they skip with them where the role set lacks user administration or scopes.

const cookieNames = async (page: Page) =>
	(await page.context().cookies()).map((c) => c.name);

test.describe(() => {
	test.use({ extraHTTPHeaders: ownAddress('nojs: wrong password') });

	test('a wrong password is refused with the username kept, and the right one signs in', async ({ page }) => {
		await page.goto('/login');
		await page.getByLabel('Username').fill(person.username);
		await page.getByLabel('Password').fill(`${person.password}-wrong`);
		await page.getByRole('button', { name: 'Sign in', exact: true }).click();
		await expect(page.getByText('Incorrect username or password')).toBeVisible();
		await expect(page).toHaveURL('/login');
		await expect(page.getByLabel('Username')).toHaveValue(person.username);
		await expect(page.getByLabel('Password')).toHaveValue('');
		expect(await cookieNames(page)).not.toContain(sessionCookie);

		await page.getByLabel('Password').fill(person.password);
		await page.getByRole('button', { name: 'Sign in', exact: true }).click();
		await expectHome(page);
		await expectSignedInAs(page, person.username);
		expect(await cookieNames(page)).toContain(sessionCookie);
	});
});

test('the sign-in form returns to the page asked for, and never leaves the app', async ({ page }) => {
	const signInHere = async () => {
		await page.getByLabel('Username').fill(person.username);
		await page.getByLabel('Password').fill(person.password);
		await page.getByRole('button', { name: 'Sign in', exact: true }).click();
	};
	await page.goto('/account');
	await expect(page).toHaveURL('/login?next=%2Faccount');
	await signInHere();
	await expect(page).toHaveURL('/account');
	await endSession(page);
	await page.goto(`/login?next=${encodeURIComponent('//elsewhere.example/x')}`);
	await signInHere();
	await expectHome(page);
});

test('Sign in with single sign-on posts to the provider: someone in none of the role groups is refused', async ({ page }) => {
	await atProvider(ssoPerson('other-commsgun-x'));
	await page.goto('/login');
	await page.getByRole('button', { name: 'Sign in with single sign-on' }).click();
	await expect(page).toHaveURL('/login?sso=no_access');
	await expect(page.getByText('This account may not sign in here')).toBeVisible();
	expect(await cookieNames(page)).not.toContain(sessionCookie);
});

test('signing out is a form: it returns to /login and removes the session cookie', async ({ page }) => {
	await signIn(page, person);
	await page.getByRole('navigation', { name: 'Primary' }).getByRole('button', { name: 'Sign out' }).click();
	await expect(page).toHaveURL('/login');
	expect(await cookieNames(page)).not.toContain(sessionCookie);
});

test('Link single sign-on posts to the provider, and its outcome shows on /account', async ({ page }) => {
	await signIn(page, member);
	await atProvider({ ...ssoPerson(), groups: null });
	await page.goto('/account');
	await page.getByRole('button', { name: 'Link single sign-on' }).click();
	await expect(page).toHaveURL('/account?sso=no_groups');
	await expect(page.getByText('did not say which groups you are in, so the account was not linked')).toBeVisible();
});

test.describe(() => {
	test.use({ extraHTTPHeaders: ownAddress('nojs: change password') });

	test('changing the password refuses a mismatch, a short, a long and a wrong current one, then saves', async ({ page }) => {
		const next = `${member.password}-nojs`;
		const change = async (current: string, password: string, repeat: string) => {
			await page.getByLabel('Current password').fill(current);
			await page.getByLabel('New password', { exact: true }).fill(password);
			await page.getByLabel('Repeat the new password').fill(repeat);
			await page.getByRole('button', { name: 'Change password' }).click();
		};
		await signIn(page, member);
		await page.goto('/account');
		await change(member.password, next, `${next}-x`);
		await expect(page.getByLabel('Repeat the new password')).toHaveAccessibleDescription(
			'The passwords do not match'
		);
		await change(member.password, 'too-short', 'too-short');
		await expect(page.getByLabel('New password', { exact: true })).toHaveAccessibleDescription(
			'Use at least 16 characters'
		);
		await change(member.password, 'a'.repeat(1025), 'a'.repeat(1025));
		await expect(page.getByLabel('New password', { exact: true })).toHaveAccessibleDescription(
			'Use a shorter password'
		);
		await change(`${member.password}-wrong`, next, next);
		await expect(page.getByLabel('Current password')).toHaveAccessibleDescription(
			'The current password is wrong'
		);
		await change(member.password, next, next);
		await expect(page.getByText('Your password has been changed.')).toBeVisible();
		await expect(page.getByLabel('Current password')).toHaveValue('');

		// Back to the first password, so every other test signs the member in as before.
		await change(next, member.password, member.password);
		await expect(page.getByText('Your password has been changed.')).toBeVisible();
	});
});
