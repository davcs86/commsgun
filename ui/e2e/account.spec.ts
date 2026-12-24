// tenantkit: generated, do not edit
import { expect, test } from '@playwright/test';
import { changer, endSession, member, ownAddress, signIn } from './env';

test.describe(() => {
	test.use({ extraHTTPHeaders: ownAddress('account: old password stops working') });

	test('changing the password on /account replaces the old one', async ({ page }) => {
		const next = `${changer.password}-next`;
		await signIn(page, changer);
		await page.goto('/account');
		await page.getByLabel('Current password').fill(changer.password);
		await page.getByLabel('New password', { exact: true }).fill(next);
		await page.getByLabel('Repeat the new password').fill(next);
		await page.getByRole('button', { name: 'Change password' }).click();
		await expect(page.getByText('Password changed')).toBeVisible();
		await expect(page.getByLabel('Current password')).toHaveValue('');

		await endSession(page);
		await page.goto('/login');
		await page.getByLabel('Username').fill(changer.username);
		await page.getByLabel('Password').fill(changer.password);
		await page.getByRole('button', { name: 'Sign in', exact: true }).click();
		await expect(page.getByText('Incorrect username or password')).toBeVisible();

		await signIn(page, { username: changer.username, password: next });
	});
});

test('a wrong current password is said at its field, and the form stays filled', async ({ page }) => {
	await signIn(page, member);
	await page.goto('/account');
	await page.getByLabel('Current password').fill(`${member.password}-wrong`);
	await page.getByLabel('New password', { exact: true }).fill(`${member.password}-next`);
	await page.getByLabel('Repeat the new password').fill(`${member.password}-next`);
	await page.getByRole('button', { name: 'Change password' }).click();
	await expect(page.getByLabel('Current password')).toHaveAccessibleDescription(
		'The current password is wrong'
	);
	await expect(page.getByLabel('Current password')).toBeFocused();
	await expect(page.getByLabel('New password', { exact: true })).toHaveValue(`${member.password}-next`);
});
