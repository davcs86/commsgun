// tenantkit: generated, do not edit
import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { origin } from './env';
import { reach, viewport, views, WIDTHS } from './views';

// Every kit page, and every sheet and dialog open, passes axe in both themes at the design system's three widths.
const at = (widths: readonly number[]) =>
	widths.length === 1
		? `${widths[0]} px`
		: `${widths.slice(0, -1).join(', ')} and ${widths.at(-1)} px`;

for (const theme of ['light', 'dark'] as const) {
	test.describe(`${theme} theme`, () => {
		test.use({ colorScheme: theme });
		test.beforeEach(async ({ context }) => {
			await context.addCookies([{ name: 'tenantkit_theme', value: theme, url: origin }]);
		});

		for (const view of views) {
			const widths = view.widths ?? WIDTHS;
			test(`${view.title} passes axe at ${at(widths)}`, async ({ page }) => {
				const skip = await reach(page, view);
				test.skip(skip !== undefined, skip);
				try {
					for (const width of widths) {
						await test.step(`${width} px`, async () => {
							await page.setViewportSize(viewport(width));
							await view.open(page);
							await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
							const { violations } = await new AxeBuilder({ page }).analyze();
							expect.soft(violations, `axe at ${width} px`).toEqual([]);
						});
					}
				} finally {
					await view.cleanup?.(page);
				}
			});
		}
	});
}
