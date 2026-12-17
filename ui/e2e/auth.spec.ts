// tenantkit: generated, do not edit
import { expect, test } from '@playwright/test';
import { nobody, origin, ownAddress, person, secondOrigin, sessionCookie, signIn } from './env';

test('an anonymous visitor is sent to /login, with the page asked for as next', async ({ page }) => {
	await page.goto('/');
	await expect(page).toHaveURL('/login');
	for (const path of ['/account', '/account?from=e2e', '/no-such-page']) {
		await page.goto(path);
		await expect(page).toHaveURL(`/login?next=${encodeURIComponent(path)}`);
	}
	await expect(page.getByRole('button', { name: 'Sign in', exact: true })).toBeVisible();
});

test.describe(() => {
	test.use({ extraHTTPHeaders: ownAddress('auth: wrong password') });

	test('a wrong password shows the error and keeps the username', async ({ page }) => {
		await page.goto('/login');
		await page.getByLabel('Username').fill(person.username);
		await page.getByLabel('Password').fill(`${person.password}-wrong`);
		await page.getByRole('button', { name: 'Sign in', exact: true }).click();
		await expect(page.getByText('The username or password is not right')).toBeVisible();
		await expect(page).toHaveURL('/login');
		await expect(page.getByLabel('Username')).toHaveValue(person.username);
		expect((await page.context().cookies()).map((c) => c.name)).not.toContain(sessionCookie);
	});
});

/** Next values that leave the app or enter the sign-in flow: each signs in to the home page instead. */
const ELSEWHERE = [
	'//elsewhere.example/x',
	'/\\elsewhere.example/x',
	'https://elsewhere.example/x',
	'javascript:alert(1)',
	'/auth/callback?code=x',
	'account'
];

test('signing in returns to the page asked for, and never leaves the app', async ({ page }) => {
	const signInHere = async () => {
		await page.getByLabel('Username').fill(person.username);
		await page.getByLabel('Password').fill(person.password);
		await page.getByRole('button', { name: 'Sign in', exact: true }).click();
	};
	await page.goto('/account?from=e2e');
	await signInHere();
	await expect(page).toHaveURL('/account?from=e2e');
	await expect(page.getByRole('heading', { level: 1, name: 'Account' })).toBeVisible();
	for (const next of ELSEWHERE) {
		await page.context().clearCookies();
		await page.goto(`/login?next=${encodeURIComponent(next)}`);
		await signInHere();
		await expect(page, next).toHaveURL('/');
	}
});

test('signing in lands on the home page, which names the user', async ({ page }) => {
	await signIn(page, person);
	await expect(page).toHaveURL('/');
	await expect(page.getByText(`Signed in as ${person.username}`)).toBeVisible();
});

test('signing in works on another origin, as a test that starts its own UI signs in there', async ({ browser }) => {
	expect(secondOrigin, 'scripts/ui-e2e.sh starts a second UI and sets E2E_SECOND_ORIGIN').toBeTruthy();
	const context = await browser.newContext({ baseURL: secondOrigin });
	try {
		const page = await context.newPage();
		await signIn(page, person);
		expect(new URL(page.url()).origin).toBe(secondOrigin);
	} finally {
		await context.close();
	}
});

test('signing out returns to /login and removes the session cookie', async ({ page }) => {
	await signIn(page, person);
	expect((await page.context().cookies()).map((c) => c.name)).toContain(sessionCookie);
	await page.getByRole('navigation', { name: 'Primary' }).getByRole('button', { name: 'Sign out' }).click();
	await expect(page).toHaveURL('/login');
	expect((await page.context().cookies()).map((c) => c.name)).not.toContain(sessionCookie);
	await page.goto('/');
	await expect(page).toHaveURL('/login');
});

test('signing in again ends the session the browser held', async ({ page }) => {
	const session = async () =>
		(await page.context().cookies()).find((c) => c.name === sessionCookie);
	await signIn(page, person);
	const old = await session();
	expect(old).toBeDefined();
	await signIn(page, person);
	expect((await session())?.value).not.toBe(old?.value);
	await page.context().clearCookies();
	await page.context().addCookies([old!]);
	await page.goto('/');
	await expect(page).toHaveURL('/login');
});

test.describe(() => {
	test.use({ extraHTTPHeaders: ownAddress('auth: failed sign-in keeps the session') });

	test('a failed sign-in leaves the session the browser holds working', async ({ page }) => {
		await signIn(page, person);
		await page.goto('/login');
		await page.getByLabel('Username').fill(nobody());
		await page.getByLabel('Password').fill(`${person.password}-wrong`);
		await page.getByRole('button', { name: 'Sign in', exact: true }).click();
		await expect(page.getByText('The username or password is not right')).toBeVisible();
		await page.goto('/');
		await expect(page.getByText(`Signed in as ${person.username}`)).toBeVisible();
	});
});

test('a cross-origin POST to a form action is refused', async ({ request }) => {
	const foreign: Record<string, string>[] = [
		{ origin: 'https://elsewhere.example' },
		{ referer: 'https://elsewhere.example/login' }
	];
	for (const headers of foreign) {
		const res = await request.post('/login', {
			form: { username: person.username, password: person.password },
			headers,
			maxRedirects: 0
		});
		// SvelteKit refuses a cross-site form post itself; the origin guard refuses the rest.
		expect([400, 403]).toContain(res.status());
		expect(res.headers()['set-cookie'] ?? '').not.toContain(sessionCookie);
		const json = await request.post('/login', {
			data: { username: person.username, password: person.password },
			headers,
			maxRedirects: 0
		});
		expect(json.status()).toBe(400);
		expect(await json.text()).toBe('Bad origin');
	}
	const same = await request.post('/login', {
		form: { username: nobody(), password: `${person.password}-wrong` },
		headers: { origin, ...ownAddress('auth: same-origin post') },
		maxRedirects: 0
	});
	expect(same.status()).toBe(401);
});

test('the server renders the theme cookie', async ({ request }) => {
	for (const theme of ['light', 'dark']) {
		const res = await request.get('/login', { headers: { cookie: `tenantkit_theme=${theme}` } });
		expect(await res.text()).toContain(`data-theme="${theme}"`);
	}
});
