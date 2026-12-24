// tenantkit: generated, do not edit
import { expect, test, type Page } from '@playwright/test';
import {
	atProvider,
	endSession,
	expectHome,
	expectSignedInAs,
	issuer,
	lastAuthorize,
	linker,
	member,
	memberRole,
	memberRoleSkipReason,
	origin,
	roleGroup,
	sessionCookie,
	signIn,
	ssoPerson,
	ssoSigner,
	ssoSignIn
} from './env';

/** The group of a role without user administration, so this file adds no administrator; skips without one. */
function memberGroup(): string {
	const reason = memberRoleSkipReason();
	test.skip(reason !== undefined, reason);
	return roleGroup(memberRole!);
}
const oidcCookie = '__Host-commsgun_oidc';

const session = async (page: Page) =>
	(await page.context().cookies()).find((c) => c.name === sessionCookie)?.value;

async function startAtLogin(page: Page) {
	await page.goto('/login');
	await page.getByRole('button', { name: 'Sign in with single sign-on' }).click();
}

test('the provider signs a person in, with a session token the browser did not hold', async ({
	page,
	browser
}) => {
	const planted = { name: sessionCookie, value: 'planted-elsewhere', path: '/', secure: true };
	await page.context().addCookies([{ ...planted, domain: new URL(origin).hostname }]);
	const who = ssoSigner(memberGroup());
	await ssoSignIn(page, who);
	await expectHome(page);
	await expectSignedInAs(page, who.username);
	expect(await session(page)).not.toBe('planted-elsewhere');

	// The same without JavaScript: Sign in with single sign-on is a form that posts to /auth/login.
	const plainContext = await browser.newContext({ baseURL: origin, javaScriptEnabled: false });
	const plain = await plainContext.newPage();
	await ssoSignIn(plain, who);
	await expectHome(plain);
	await expectSignedInAs(plain, who.username);
	await plainContext.close();
});

test('a person in none of this tenant\'s role groups is refused, with no session', async ({ page }) => {
	await atProvider(ssoPerson(`other-${roleGroup('x')}`, 'commsgun'));
	await startAtLogin(page);
	await expect(page).toHaveURL('/login?sso=no_access');
	await expect(page.getByText('This account may not sign in here')).toBeVisible();
	expect(await session(page)).toBeUndefined();
});

test('a provider that says nothing of the groups signs nobody in, asking for an administrator', async ({
	page
}) => {
	await atProvider({ ...ssoPerson(), groups: null });
	await startAtLogin(page);
	await expect(page).toHaveURL('/login?sso=no_groups');
	await expect(page.getByText('did not say which groups you are in')).toBeVisible();
	expect(await session(page)).toBeUndefined();
});

test('a callback is spent at its first use: replaying it signs nobody in', async ({ page }) => {
	const who = ssoSigner(memberGroup());
	// With nobody to sign in the provider answers 400 and the browser stops there, holding the cookie of the
	// sign-in under way: it is read from the browser's jar, never from a request's headers, which can lack it.
	expect((await fetch(`${issuer}/e2e/next`, { method: 'POST', body: 'null' })).status).toBe(200);
	await page.goto('/login');
	const app = new URL(page.url()).origin;
	await page.getByRole('button', { name: 'Sign in with single sign-on' }).click();
	await page.waitForURL((url) => url.href.startsWith(`${issuer}/authorize?`));
	const authorize = page.url();
	const oidc = (await page.context().cookies(app)).find((c) => c.name === oidcCookie)?.value;
	expect(oidc).toBeTruthy();
	let callback: string | undefined;
	page.on('request', (r) => {
		if (new URL(r.url()).pathname === '/auth/callback') callback = r.url();
	});
	await atProvider(who);
	await page.goto(authorize);
	await page.waitForURL(
		(url) => url.origin === app && url.pathname !== '/login' && !url.pathname.startsWith('/auth/')
	);
	expect(await session(page)).toBeDefined();
	expect(callback).toBeDefined();
	const res = await page.request.get(callback!, {
		headers: { cookie: `${oidcCookie}=${oidc}` },
		maxRedirects: 0
	});
	expect(res.status()).toBe(303);
	expect(res.headers().location).toBe('/login?sso=retry');
	expect(res.headers()['set-cookie'] ?? '').not.toContain(`${sessionCookie}=`);
});

test('a stray navigation to the callback, with no sign-in under way, asks to sign in again', async ({ page }) => {
	await page.goto('/auth/callback?code=forged&state=forged');
	await expect(page).toHaveURL('/login?sso=retry');
	await expect(page.getByText('That sign-in was interrupted or replaced by another one. Sign in again.')).toBeVisible();
	expect(await session(page)).toBeUndefined();
});

test('a cross-origin POST starts no sign-in and no link, even with the session', async ({ page }) => {
	await ssoSignIn(page, ssoSigner(memberGroup()));
	// SvelteKit refuses a cross-site form post itself; the origin guard refuses every other shape.
	for (const path of ['/auth/login', '/auth/link']) {
		for (const body of [{ form: {} }, { data: {} }]) {
			const res = await page.request.post(path, {
				...body,
				headers: { origin: 'https://elsewhere.example' },
				maxRedirects: 0
			});
			expect([400, 403]).toContain(res.status());
			expect(res.headers().location ?? '').not.toContain(issuer);
			expect(res.headers()['set-cookie'] ?? '').not.toContain(oidcCookie);
		}
	}
	const same = await page.request.post('/auth/link', { headers: { origin }, maxRedirects: 0 });
	expect(same.status()).toBe(303);
	expect(same.headers().location ?? '').toMatch(new RegExp(`^(${issuer}/authorize\\?|/account)`));
});

test('single sign-on returns to the page asked for, and never leaves the app', async ({ page, browser }) => {
	const who = ssoSigner(memberGroup());
	await page.goto('/account?from=e2e');
	await expect(page).toHaveURL(`/login?next=${encodeURIComponent('/account?from=e2e')}`);
	await atProvider(who);
	await page.getByRole('button', { name: 'Sign in with single sign-on' }).click();
	await expect(page).toHaveURL('/account?from=e2e');
	for (const next of ['//elsewhere.example/x', '/\\elsewhere.example/x', 'https://elsewhere.example/x', '/auth/login']) {
		await endSession(page);
		await atProvider(who);
		await page.goto(`/login?next=${encodeURIComponent(next)}`);
		await page.getByRole('button', { name: 'Sign in with single sign-on' }).click();
		await expectHome(page, next);
	}

	// The same without JavaScript: the form posts the page's next to /auth/login.
	const plainContext = await browser.newContext({ baseURL: origin, javaScriptEnabled: false });
	const plain = await plainContext.newPage();
	await plain.goto('/account');
	await expect(plain).toHaveURL('/login?next=%2Faccount');
	await atProvider(who);
	await plain.getByRole('button', { name: 'Sign in with single sign-on' }).click();
	await expect(plain).toHaveURL('/account');
	await plainContext.close();
});
test('a first sign-in under a local username creates nothing and is refused', async ({ page }) => {
	await atProvider({ ...ssoPerson(memberGroup()), username: member.username.toUpperCase() });
	await startAtLogin(page);
	await expect(page).toHaveURL('/login?sso=no_access');
	await expect(page.getByText('This account may not sign in here')).toBeVisible();
	expect(await session(page)).toBeUndefined();
});

/** Whether the Account page's load says that the provider knows the person: a data answer holds each value by its index. */
async function accountLinked(page: Page): Promise<unknown> {
	const answer = (await (await page.request.get('/account/__data.json')).json()) as {
		nodes: { data: [Record<string, number>, ...unknown[]] }[];
	};
	const { data } = answer.nodes.at(-1)!;
	return data[data[0].ssoAccountLinked];
}

test('linking asks the provider for a fresh sign-in and attaches it to the signed-in user', async ({
	page
}) => {
	await signIn(page, linker);
	expect(await accountLinked(page)).toBe(false);
	// The address of a link that went through says nothing about who is linked.
	await page.goto('/account?sso=linked');
	await expect(page.getByRole('button', { name: 'Link single sign-on' })).toBeVisible();
	await expect(page.getByText('This account is linked to single sign-on.')).toHaveCount(0);
	const before = await session(page);
	const who = ssoPerson(memberGroup());
	await atProvider(who);
	await page.goto('/account');
	await page.getByRole('button', { name: 'Link single sign-on' }).click();
	await expect(page).toHaveURL('/account?sso=linked');
	await expect(page.getByText('This account is linked to single sign-on.')).toBeVisible();
	await expect(page.getByRole('button', { name: 'Link single sign-on' })).toHaveCount(0);
	const asked = await lastAuthorize();
	expect([asked.prompt, asked.max_age]).toEqual(['login', '1']);
	expect(await session(page)).not.toBe(before);
	expect(await accountLinked(page)).toBe(true);

	await endSession(page);
	await ssoSignIn(page, who);
	await expectHome(page);
	await expectSignedInAs(page, linker.username);
	expect(await accountLinked(page)).toBe(true);
	// A later visit says so too.
	await page.goto('/account');
	await expect(page.getByText('This account is linked to single sign-on.')).toBeVisible();
	await expect(page.getByRole('button', { name: 'Link single sign-on' })).toHaveCount(0);
});
