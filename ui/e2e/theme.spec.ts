// tenantkit: generated, do not edit
import { expect, test, type Page } from '@playwright/test';
import { origin } from './env';

// The theme is right before first paint: the kit's hook puts the resolution script first in <head>, and without
// JavaScript the tokens' prefers-color-scheme block serves auto.

const themeCookie = (value: string) => [{ name: 'tenantkit_theme', value, url: origin }];

const background = (page: Page) =>
	page
		.locator('html')
		.evaluate((el) => getComputedStyle(el).getPropertyValue('--background').trim());

test('the first response carries the theme script before any stylesheet', async ({ request }) => {
	const html = await (await request.get('/login')).text();
	const head = html.slice(0, html.indexOf('</head>'));
	const script = head.indexOf('<script');
	const stylesheet = head.search(/<link[^>]*rel="stylesheet"|<style/);
	expect(script, 'a script in <head>').toBeGreaterThan(-1);
	expect(head.slice(script, head.indexOf('</script>', script)), 'the first script').toContain(
		'data-resolved'
	);
	expect(stylesheet, 'a stylesheet in <head>').toBeGreaterThan(-1);
	expect(script).toBeLessThan(stylesheet);
});

for (const [theme, device, resolved] of [
	['light', 'dark', 'light'],
	['dark', 'light', 'dark'],
	['auto', 'light', 'light'],
	['auto', 'dark', 'dark']
] as const) {
	test.describe(`${theme} on a ${device} device`, () => {
		test.use({ colorScheme: device });

		test(`with JavaScript, the page is ${resolved} before DOMContentLoaded`, async ({
			context,
			page
		}) => {
			await context.addCookies(themeCookie(theme));
			await page.addInitScript(() => {
				document.addEventListener('DOMContentLoaded', () => {
					document.documentElement.dataset.resolvedAtLoad =
						document.documentElement.dataset.resolved ?? 'unset';
				});
			});
			await page.goto('/login');
			await expect(page.locator('html')).toHaveAttribute('data-resolved-at-load', resolved);
		});
	});
}

test.describe('without JavaScript on a dark device', () => {
	test.use({ javaScriptEnabled: false, colorScheme: 'dark' });

	test('auto shows the dark tokens, served by the media block', async ({ context, page }) => {
		const backgroundOf = async (theme: string) => {
			await context.addCookies(themeCookie(theme));
			await page.goto('/login');
			await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
			expect(await page.locator('html').getAttribute('data-resolved'), 'no script ran').toBeNull();
			return background(page);
		};
		const auto = await backgroundOf('auto');
		expect(auto).toBe(await backgroundOf('dark'));
		expect(auto).not.toBe(await backgroundOf('light'));
	});
});
