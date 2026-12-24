// tenantkit: generated, do not edit
import { expect, test, type Locator, type Page } from '@playwright/test';
import { person, signIn } from './env';
import { viewport } from './views';

// The design system's shell around every kit page: below 768 px a Primary navigation along the bottom whose More
// sheet holds every entry that is not a tab; from 768 px a side navigation with every entry. Change theme and Sign
// out come last in both. The app's own entries (src/lib/nav.ts) may add tabs and rows, so the kit's are checked in
// their order wherever they stand, not as the whole list.

/** The kit's entries, in order: Users and Roles only for someone who may read users. */
async function kitEntries(page: Page): Promise<string[]> {
	const status = (await page.request.get('/admin/roles')).status();
	expect([200, 403], '/admin/roles answers').toContain(status);
	return ['Account', ...(status === 200 ? ['Users', 'Roles'] : [])];
}

/** labels appear in texts in this order, next to each other. */
function expectRun(texts: string[], labels: string[]) {
	const at = texts.indexOf(labels[0]);
	expect(at, `${labels[0]} in ${JSON.stringify(texts)}`).toBeGreaterThanOrEqual(0);
	expect(texts.slice(at, at + labels.length)).toEqual(labels);
}

const trimmed = async (items: Locator) =>
	(await items.allInnerTexts()).map((t) => t.replace(/\s+/g, ' ').trim());

async function atAccount(page: Page) {
	await page.goto('/account');
	// Hydrated, so the shell's buttons open their sheets.
	await page.waitForLoadState('networkidle');
}

test.describe('at 390 px', () => {
	test.use({ viewport: viewport(390) });

	test('the Primary navigation runs along the bottom, and its More sheet lists the entries, then Change theme, then Sign out', async ({
		page
	}) => {
		await signIn(page, person);
		const entries = await kitEntries(page);
		await atAccount(page);

		const nav = page.getByRole('navigation', { name: 'Primary' });
		await expect(nav).toHaveCount(1);
		const box = (await nav.boundingBox())!;
		expect(box.x).toBe(0);
		expect(box.width).toBeCloseTo(390, 0);
		expect(box.y + box.height).toBeCloseTo(844, 0);
		// At most three tabs, then More.
		expect(await nav.getByRole('link').count()).toBeLessThanOrEqual(3);
		await expect(nav.getByRole('button')).toHaveText(['More']);
		await expect(nav.getByRole('link', { name: 'Account', exact: true })).toHaveCount(0);

		const more = page.getByRole('dialog', { name: 'More' });
		await expect(async () => {
			if (!(await more.isVisible())) await nav.getByRole('button', { name: 'More' }).click();
			await expect(more).toBeVisible({ timeout: 1000 });
		}).toPass();
		const rows = await trimmed(more.getByRole('listitem'));
		expectRun(
			rows.map((r) => r.replace(/ (Light|Dark|Auto|This device)$/, '')),
			entries
		);
		expect(rows.at(-2)).toMatch(/^Change theme (Light|Dark|Auto)$/);
		expect(rows.at(-1)).toBe('Sign out This device');
		await expect(more.getByRole('link', { name: 'Account', exact: true })).toHaveAttribute(
			'aria-current',
			'page'
		);

		// Change theme replaces More with its own sheet.
		await more.getByRole('button', { name: /^Change theme/ }).click();
		const theme = page.getByRole('dialog', { name: 'Change theme' });
		await expect(theme).toBeVisible();
		await expect(more).toBeHidden();
		await theme.getByRole('button', { name: 'Done' }).click();
		await expect(theme).toBeHidden();

		// Sign out, last in More, signs out.
		await expect(async () => {
			if (!(await more.isVisible())) await nav.getByRole('button', { name: 'More' }).click();
			await expect(more).toBeVisible({ timeout: 1000 });
		}).toPass();
		// Where More is the only tab this row comes up under it, and a click within half a second is its double tap.
		await page.waitForTimeout(600);
		await more.getByRole('button', { name: /^Sign out/ }).click();
		await expect(page).toHaveURL('/login');
		await page.goto('/account');
		await expect(page).toHaveURL('/login?next=%2Faccount');
	});

	test.describe('with a finger', () => {
		test.use({ hasTouch: true, isMobile: true });

		test('a double tap on More opens the sheet, and does not tap the row that comes up under it', async ({ page }) => {
			await signIn(page, person);
			for (const gap of [150, 250, 400]) {
				await page.goto('/account');
				await page.waitForLoadState('networkidle');
				const at = (await page.getByRole('button', { name: 'More', exact: true }).boundingBox())!;
				const tap = () => page.touchscreen.tap(at.x + at.width / 2, at.y + at.height / 2);
				await tap();
				await page.waitForTimeout(gap);
				await tap();
				await page.waitForTimeout(700);
				expect(new URL(page.url()).pathname, `${gap} ms`).toBe('/account');
				await expect(page.getByRole('dialog', { name: 'More' })).toBeVisible();
			}
			// A tap after that is one.
			const signOut = page.getByRole('dialog', { name: 'More' }).getByRole('button', { name: 'Sign out' });
			await signOut.tap();
			await expect(page).toHaveURL('/login');
		});
	});
});

for (const width of [980, 1280] as const) {
	test.describe(`at ${width} px`, () => {
		test.use({ viewport: viewport(width) });

		test('a side navigation holds every entry, then Change theme, then Sign out, and there is no More', async ({
			page
		}) => {
			await signIn(page, person);
			const entries = await kitEntries(page);
			await atAccount(page);

			const nav = page.getByRole('navigation', { name: 'Primary' });
			await expect(nav).toHaveCount(1);
			const box = (await nav.boundingBox())!;
			expect(box).toMatchObject({ x: 0, y: 0, width: 225 });
			expect(box.height).toBeCloseTo(viewport(width).height, 0);
			await expect(page.getByRole('button', { name: 'More', exact: true })).toHaveCount(0);

			expectRun(await trimmed(nav.getByRole('link')), entries);
			await expect(nav.getByRole('button')).toHaveText(['Change theme', 'Sign out']);
			await expect(nav.locator('a, button').last()).toHaveText('Sign out');
			await expect(nav.getByRole('link', { name: 'Account', exact: true })).toHaveAttribute(
				'aria-current',
				'page'
			);

			await nav.getByRole('button', { name: 'Change theme' }).click();
			const theme = page.getByRole('dialog', { name: 'Change theme' });
			await expect(theme).toBeVisible();
			await theme.getByRole('button', { name: 'Done' }).click();
			await expect(theme).toBeHidden();
		});
	});
}

// tenantkit.yaml's ui switches these screens off: their pages are not served.
test('the screens switched off are not served', async ({ page }) => {
	await signIn(page, person);
	const off = [
		'/account/tokens',
		'/account/tokens/new',
	];
	for (const path of off) {
		expect((await page.goto(path))?.status(), path).toBe(404);
	}
});
