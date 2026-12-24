// tenantkit: generated, do not edit
import { expect, type Locator, type Page } from '@playwright/test';
import { adminSkipReason, linked, openUserRow, person, signIn } from './env';

/** The design system's three layouts: the phone, the side navigation (from 768 px) and the wide layout. */
export const WIDTHS = [390, 980, 1280] as const;
export type Width = (typeof WIDTHS)[number];
/** Each width's viewport, as the visual projects have it. */
export const viewport = (width: Width) => ({ width, height: width === 390 ? 844 : 800 });

/**
 * A kit page, or one of its sheets and dialogs open, as a test reaches it. `open` navigates afresh at the current
 * viewport and resolves once the view shows, with the open sheet or dialog for a state and undefined for a page.
 */
export type View = {
	title: string;
	/** nobody: signed out; person: signed in; administrator: signed in, skipping as adminSkipReason says. */
	who: 'nobody' | 'person' | 'administrator';
	/** The widths the view exists at; all three by default. */
	widths?: readonly Width[];
	/** Once, after signing in: makes what the view shows, or returns why it cannot (and the test skips). */
	prepare?: (page: Page) => Promise<string | undefined>;
	open: (page: Page) => Promise<Locator | undefined>;
	/** Once, at the end, whatever happened: removes what prepare made. */
	cleanup?: (page: Page) => Promise<void>;
};

/** Signs in as the view needs; a reason to skip, if the view cannot be shown to person. */
export async function reach(page: Page, view: View): Promise<string | undefined> {
	if (view.who === 'nobody') return undefined;
	await signIn(page, person);
	if (view.who === 'administrator') {
		const skip = await adminSkipReason(page);
		if (skip !== undefined) return skip;
	}
	return view.prepare?.(page);
}

/** Loads path and waits for the app to hydrate, so a click opens a sheet rather than following its link. */
async function hydrated(page: Page, path: string) {
	await page.goto(path);
	await page.waitForLoadState('networkidle');
}

async function atPage(page: Page, path: string): Promise<undefined> {
	expect((await page.goto(path))?.status(), path).toBe(200);
	await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
	return undefined;
}

/** Opens the dialog of that name by clicking trigger, retried until it shows. */
async function dialog(
	page: Page,
	trigger: () => Locator,
	name: string,
	role: 'dialog' | 'alertdialog' = 'dialog'
) {
	const sheet = page.getByRole(role, { name, exact: true });
	await expect(async () => {
		if (!(await sheet.isVisible())) await trigger().click();
		await expect(sheet).toBeVisible({ timeout: 1000 });
	}).toPass();
	return sheet;
}

const isPhone = (page: Page) => (page.viewportSize()?.width ?? 0) < 768;

async function more(page: Page) {
	return dialog(page, () => page.getByRole('button', { name: 'More', exact: true }), 'More');
}

/** The Users page with that user's row open. */
async function openUser(page: Page, username: string) {
	expect((await page.goto('/admin/users'))?.status()).toBe(200);
	await openUserRow(page, username);
}

/** The Reset password page of person, read from their row's link. */
async function resetPasswordPath(page: Page): Promise<string> {
	await openUser(page, person.username);
	const link = page.getByRole('link', {
		name: `Reset password for ${person.username}`,
		exact: true
	});
	const href = await link.getAttribute('href');
	expect(href, 'the Reset password link').toMatch(/^\/admin\/users\/[^/]+\/password$/);
	return href!;
}

/** The Change single sign-on page of the user linked beforehand, read from their row's link. */
async function relinkPath(page: Page): Promise<string> {
	await openUser(page, linked.viewed.username);
	const link = page.getByRole('link', {
		name: `Change single sign-on for ${linked.viewed.username}`,
		exact: true
	});
	const href = await link.getAttribute('href');
	expect(href, 'the Change single sign-on link').toMatch(/^\/admin\/users\/[^/]+\/relink$/);
	return href!;
}

/** Every kit page, then every sheet and dialog it opens. */
export const views: View[] = [
	{ title: '/login', who: 'nobody', open: (page) => atPage(page, '/login') },
	{ title: '/', who: 'person', open: (page) => atPage(page, '/') },
	{ title: '/account', who: 'person', open: (page) => atPage(page, '/account') },
	{ title: '/admin/users', who: 'administrator', open: (page) => atPage(page, '/admin/users') },
	{
		title: 'a user\'s open row',
		who: 'administrator',
		open: async (page) => {
			await openUser(page, person.username);
			return undefined;
		}
	},
	{ title: '/admin/roles', who: 'administrator', open: (page) => atPage(page, '/admin/roles') },
	{
		title: '/admin/users/new',
		who: 'administrator',
		open: (page) => atPage(page, '/admin/users/new')
	},
	{
		title: '/admin/users/[id]/password',
		who: 'administrator',
		open: async (page) => atPage(page, await resetPasswordPath(page))
	},
	{
		title: '/admin/users/[id]/relink',
		who: 'administrator',
		open: async (page) => atPage(page, await relinkPath(page))
	},
	{
		title: 'the More sheet',
		who: 'person',
		widths: [390],
		open: async (page) => {
			await hydrated(page, '/');
			return more(page);
		}
	},
	{
		title: 'the Change theme sheet',
		who: 'person',
		open: async (page) => {
			await hydrated(page, '/');
			const from = isPhone(page)
				? await more(page)
				: page.getByRole('navigation', { name: 'Primary' }).filter({ visible: true });
			return dialog(page, () => from.getByRole('button', { name: 'Change theme' }), 'Change theme');
		}
	},
	{
		title: 'the Add user sheet',
		who: 'administrator',
		open: async (page) => {
			await hydrated(page, '/admin/users');
			return dialog(
				page,
				() => page.getByRole('link', { name: 'Add user', exact: true }),
				'Add user'
			);
		}
	},
	{
		title: 'the Reset password sheet',
		who: 'administrator',
		open: async (page) => {
			await openUser(page, person.username);
			const name = `Reset password for ${person.username}`;
			return dialog(page, () => page.getByRole('link', { name, exact: true }), name);
		}
	},
	{
		title: 'the Roles sheet',
		who: 'administrator',
		open: async (page) => {
			await openUser(page, person.username);
			return dialog(
				page,
				() => page.getByRole('button', { name: `Edit roles for ${person.username}`, exact: true }),
				`Roles for ${person.username}`
			);
		}
	},
	{
		title: 'the Change single sign-on sheet',
		who: 'administrator',
		open: async (page) => {
			await openUser(page, linked.viewed.username);
			const name = `Change single sign-on for ${linked.viewed.username}`;
			return dialog(page, () => page.getByRole('link', { name, exact: true }), name);
		}
	},
	{
		title: 'the Unlink single sign-on dialog',
		who: 'administrator',
		open: async (page) => {
			await openUser(page, linked.viewed.username);
			const name = `Unlink single sign-on for ${linked.viewed.username}`;
			return dialog(
				page,
				() => page.getByRole('button', { name, exact: true }),
				`${name}?`,
				'alertdialog'
			);
		}
	}
];
