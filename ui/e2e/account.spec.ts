// tenantkit: generated, do not edit
import { readFileSync } from 'node:fs';
import { expect, test } from '@playwright/test';
import { changer, endSession, member, ownAddress, signIn } from './env';

test.describe(() => {
	test.use({ extraHTTPHeaders: ownAddress('account: old password stops working') });

	test('changing the password on /account replaces the old one', async ({ page, browser }) => {
		const next = `${changer.password}-next`;
		const other = await browser.newContext();
		await signIn(await other.newPage(), changer);
		await signIn(page, changer);
		await page.goto('/account');
		// An app may leave the list out.
		const listed = readFileSync('src/lib/slots/account.ts', 'utf8').includes('devicesSection');
		const devices = page.getByRole('list', { name: 'Signed-in devices' }).getByRole('listitem');
		if (listed) await expect(devices).toHaveCount(2);
		await page.getByLabel('Current password').fill(changer.password);
		await page.getByLabel('New password', { exact: true }).fill(next);
		await page.getByLabel('Repeat the new password').fill(next);
		await page.getByRole('button', { name: 'Change password' }).click();
		await expect(page.getByText('Password changed')).toBeVisible();
		await expect(page.getByLabel('Current password')).toHaveValue('');
		// The change signed the other device out.
		if (listed) await expect(devices).toHaveCount(1);
		await expect(page.getByText('Password changed')).toBeVisible();
		await other.close();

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
