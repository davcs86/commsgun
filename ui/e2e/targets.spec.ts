// tenantkit: generated, do not edit
import { expect, test } from '@playwright/test';
import { endSession, personRole } from './env';
import { reach, viewport, views } from './views';

// The design system's layout floor at a phone's width (390 px), on every kit page and every sheet and dialog open:
// each control at least 44 × 44 px, text at least 12 px, and no horizontal scroll, also with text at 200 %.
const TARGETS = 'a, button, input, select, textarea, summary, [role=button]';
const MIN_TARGET = 44;
const MIN_TEXT = 12;
// Layout rounds to fractions of a pixel: 2.75rem is 44 px, never 43.99.
const EPSILON = 0.01;

type Floor = {
	root: Element | null;
	selector: string;
	minTarget: number;
	minText: number;
	epsilon: number;
};

/** The controls and text under root (the open sheet or dialog, else the page) that miss the floor. Runs in the page. */
function measure({ root, selector, minTarget, minText, epsilon }: Floor) {
	const scope = root ?? document.body;
	// Off-screen until focused (a skip link, sr-only text) or hidden: neither a target nor visible text.
	const hidden = (el: Element) => {
		if (!el.checkVisibility({ visibilityProperty: true, opacityProperty: true })) return true;
		for (let a: Element | null = el; a; a = a.parentElement) {
			const style = getComputedStyle(a);
			if (style.clip !== 'auto' && style.position === 'absolute') return true;
			if (style.clipPath === 'inset(50%)') return true;
		}
		const box = el.getBoundingClientRect();
		return box.width <= 1 && box.height <= 1;
	};
	const describe = (el: Element) => {
		const type = el.getAttribute('type');
		const name =
			el.getAttribute('aria-label') ||
			(el.textContent ?? '').replace(/\s+/g, ' ').trim() ||
			el.getAttribute('name') ||
			'';
		return `<${el.tagName.toLowerCase()}${type ? ` type=${type}` : ''}> "${name.slice(0, 60)}"`;
	};
	const small: string[] = [];
	for (const el of [scope, ...scope.querySelectorAll(selector)]) {
		if (!el.matches(selector) || hidden(el)) continue;
		if (el instanceof HTMLInputElement && el.type === 'hidden') continue;
		// Not a pointer target: the platform's own input behind a custom checkbox, say.
		if (getComputedStyle(el).pointerEvents === 'none') continue;
		// A checkbox or radio inside its label: the whole row is the target.
		const label = el.closest('label');
		const labels = 'labels' in el ? (el.labels as NodeListOf<HTMLLabelElement> | null) : null;
		const target = label && labels && [...labels].includes(label) ? label : el;
		const box = target.getBoundingClientRect();
		if (box.width < minTarget - epsilon || box.height < minTarget - epsilon) {
			small.push(`${describe(el)} is ${+box.width.toFixed(2)} × ${+box.height.toFixed(2)} px`);
		}
	}
	const tiny: string[] = [];
	const walker = document.createTreeWalker(scope, NodeFilter.SHOW_TEXT);
	for (let node = walker.nextNode(); node; node = walker.nextNode()) {
		const text = (node.textContent ?? '').replace(/\s+/g, ' ').trim();
		const el = node.parentElement;
		if (!text || !el || hidden(el)) continue;
		const size = parseFloat(getComputedStyle(el).fontSize);
		if (size < minText - epsilon) tiny.push(`"${text.slice(0, 60)}" is ${size} px`);
	}
	return { small, tiny: [...new Set(tiny)] };
}

/**
 * How far the page, and the open sheet or dialog, scroll sideways; when either does, the innermost elements that
 * stick out, to name the cause. A table scrolls inside its own region, which is allowed. Runs in the page.
 */
function overflow(root: Element | null) {
	const scroller = document.scrollingElement!;
	const page = Math.max(0, scroller.scrollWidth - innerWidth);
	const sheet = root ? Math.max(0, root.scrollWidth - root.clientWidth) : 0;
	const right = root ? Math.min(innerWidth, root.getBoundingClientRect().right) : innerWidth;
	const past =
		page + sheet === 0
			? []
			: [...(root ?? document.body).querySelectorAll('*')]
					.filter((el) => el.getBoundingClientRect().right > right + 0.5 && el.checkVisibility())
					.filter((el, _, all) => !all.some((other) => other !== el && el.contains(other)))
					.slice(0, 5)
					.map(
						(el) => `<${el.tagName.toLowerCase()}> "${(el.textContent ?? '').trim().slice(0, 40)}"`
					);
	return { page, ...(root ? { sheet } : {}), past };
}

for (const view of views) {
	test(`${view.title} at 390 px: targets 44 × 44 px, text 12 px, no horizontal scroll at 100 and 200 % text`, async ({
		page
	}) => {
		// Signed in at the default width, as the admin check reads the side navigation.
		const skip = await reach(page, view);
		test.skip(skip !== undefined, skip);
		await page.setViewportSize(viewport(390));
		try {
			const scope = await view.open(page);
			// The product font, loaded, sets the sizes measured.
			await page.evaluate(() => document.fonts.ready);
			const root = scope ? await scope.elementHandle() : null;
			const { small, tiny } = await page.evaluate(measure, {
				root,
				selector: TARGETS,
				minTarget: MIN_TARGET,
				minText: MIN_TEXT,
				epsilon: EPSILON
			});
			expect.soft(small, `controls under ${MIN_TARGET} × ${MIN_TARGET} px`).toEqual([]);
			expect.soft(tiny, `text under ${MIN_TEXT} px`).toEqual([]);
			const none = root ? { page: 0, sheet: 0, past: [] } : { page: 0, past: [] };
			expect
				.soft(await page.evaluate(overflow, root), 'sideways scroll at 100 % text')
				.toEqual(none);
			await page.evaluate(() => (document.documentElement.style.fontSize = '200%'));
			expect
				.soft(await page.evaluate(overflow, root), 'sideways scroll at 200 % text')
				.toEqual(none);
		} finally {
			await view.cleanup?.(page);
		}
	});
}

const SWEEP_WIDTHS = [320, 360, 390, 768, 980, 1280];

/**
 * The names people and code give, as long as they come: 64 characters without a space. Test accounts and tokens, the
 * role, and every permission and scope on the page take one. Runs in the page.
 */
function lengthen(role: string) {
	const long = (name: string) => name.padEnd(64, '_and_corrections');
	const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
	for (let node = walker.nextNode(); node; node = walker.nextNode()) {
		const text = node.nodeValue ?? '';
		if (!text.trim() || node.parentElement?.closest('script, style, noscript')) continue;
		const next =
			text.trim() === role
				? long(role)
				: text.replace(/\be2e-[0-9a-f]+\b|\b[a-z][a-z0-9_-]*(?:[.:][a-z0-9_-]+)+\b/g, long);
		if (next !== text) node.nodeValue = next;
	}
}

/**
 * What is wider than its window: the page, or the open sheet or dialog, that scrolls sideways, and each text that
 * leaves the window, its control or its badge. What scrolls or cuts inside its own box is left out. Runs in the page.
 */
function tooWide(root: Element | null): string[] {
	const scope = root ?? document.body;
	const scroller = root ?? document.scrollingElement!;
	const out: string[] = [];
	if (scroller.scrollWidth > scroller.clientWidth)
		out.push(`${root ? 'the sheet' : 'the page'}: ${scroller.scrollWidth} > ${scroller.clientWidth}`);
	const walker = document.createTreeWalker(scope, NodeFilter.SHOW_TEXT);
	for (let node = walker.nextNode(); node; node = walker.nextNode()) {
		const el = node.parentElement;
		const text = (node.nodeValue ?? '').replace(/\s+/g, ' ').trim();
		if (!text || !el?.checkVisibility({ visibilityProperty: true })) continue;
		let skip = false;
		for (let a: Element | null = el; a && a !== scroller; a = a.parentElement) {
			const { overflowX, clipPath } = getComputedStyle(a);
			if (overflowX !== 'visible' || clipPath !== 'none') skip = a.getAttribute('data-slot') !== 'badge';
			if (skip) break;
		}
		if (skip) continue;
		const range = document.createRange();
		range.selectNodeContents(node);
		const { left, right } = range.getBoundingClientRect();
		const box = el.closest('a, button, summary, [data-slot=badge]')?.getBoundingClientRect();
		if (left < Math.max(0, box?.left ?? 0) - 0.5 || right > Math.min(innerWidth, box?.right ?? innerWidth) + 0.5)
			out.push(`"${text.slice(0, 40)}": ${Math.round(left)} to ${Math.round(right)}`);
	}
	return out;
}

// The home page is the app's own, and so are its sections of Account; the kit's devices are measured.
test('no kit page, sheet or dialog is wider than its window, from 320 to 1280 px, at 100 and 200 % text, with long names', async ({
	page
}) => {
	test.setTimeout(views.length * 20_000);
	const wide: string[] = [];
	for (const view of views.filter((v) => v.title !== '/')) {
		await page.setViewportSize(viewport(1280));
		const skip = await reach(page, view);
		try {
			if (skip !== undefined) continue;
			// Opened as a phone and as a wide window, since what opens a sheet differs.
			for (const [from, widths] of [
				[390, SWEEP_WIDTHS.filter((w) => w < 768)],
				[1280, SWEEP_WIDTHS.filter((w) => w >= 768)]
			] as const) {
				if (view.widths && !view.widths.includes(from)) continue;
				await page.setViewportSize(viewport(from));
				const scope = await view.open(page);
				await page.evaluate(() => document.fonts.ready);
				// Before the names change: a dialog is found by its own.
				const root = scope ? await scope.elementHandle() : null;
				await page.addStyleTag({
					content:
						'[data-account-section]:not(:has([data-slot=devices-section])) { display: none !important; }'
				});
				await page.evaluate(lengthen, personRole);
				for (const width of widths) {
					await page.setViewportSize({ width, height: 800 });
					for (const size of [100, 200]) {
						await page.evaluate((s) => (document.documentElement.style.fontSize = `${s}%`), size);
						for (const what of await page.evaluate(tooWide, root))
							wide.push(`${view.title}, ${width} px, ${size} %: ${what}`);
					}
				}
			}
		} finally {
			if (skip === undefined) {
				await page.evaluate(() => (document.documentElement.style.fontSize = ''));
				await view.cleanup?.(page);
			}
			// The next view signs in again, or needs nobody signed in.
			if (view.who !== 'nobody') await endSession(page);
		}
	}
	expect(wide).toEqual([]);
});
