// tenantkit: generated, do not edit
import { expect, test, type Page } from '@playwright/test';
import { expectHome, origin, person, signIn } from '../env';

// The username differs per run: shown as a fixed word, the baselines stay stable.
async function fixedUsername(page: Page) {
	// After hydration, which would put the name back.
	await page.waitForLoadState('networkidle');
	await page.evaluate((name) => {
		const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
		for (let node = walker.nextNode(); node; node = walker.nextNode()) {
			node.textContent = (node.textContent ?? '').replaceAll(name, 'person');
		}
	}, person.username);
}

/**
 * A stable capture: the product font loaded, no hover under the pointer, no motion and no caret. The Users list, where
 * an app's home may lead, is masked: it names every account of the run, in an order that differs too.
 */
async function expectScreenshot(page: Page, name: string) {
	await page.evaluate(() => document.fonts.ready);
	await page.mouse.move(0, 0);
	await expect(page).toHaveScreenshot(name, {
		fullPage: true,
		animations: 'disabled',
		caret: 'hide',
		mask: [page.getByRole('list', { name: 'Users', exact: true })]
	});
}

test('login', async ({ page }) => {
	await page.goto('/login');
	await expectScreenshot(page, 'login.png');
});

test('home and account', async ({ page }) => {
	await signIn(page, person);
	await expectHome(page);
	await fixedUsername(page);
	await expectScreenshot(page, 'home.png');
	// Only this session: the rows of signed-in devices say how long ago the others were used.
	await page.request.post('/account?/devices.signout_others', {
		headers: { origin },
		form: { confirmed: 'yes' }
	});
	await page.goto('/account');
	await fixedUsername(page);
	await expectScreenshot(page, 'account.png');
});
