// tenantkit: generated, do not edit
import { createHash, randomBytes } from 'node:crypto';
import { expect, type Page } from '@playwright/test';

function required(name: string): string {
	const value = process.env[name];
	if (!value) throw new Error(`${name} is not set; run the tests through scripts/ui-e2e.sh`);
	return value;
}

// scripts/ui-e2e.sh sets this once it has read roles.yaml: only then may a test skip for a role the tenant lacks.
required('E2E_ROLES_READ');
/** The role scripts/ui-e2e.sh gave person: one that manages users, else any role roles.yaml declares. */
export const personRole = required('E2E_PERSON_ROLE');

/** Accounts scripts/ui-e2e.sh created with the API's admin CLI for this run; only person is an administrator. */
export const person = { username: required('E2E_USERNAME'), password: required('E2E_PASSWORD') };
export const changer = {
	username: required('E2E_CHANGER_USERNAME'),
	password: required('E2E_CHANGER_PASSWORD')
};
/** Holds no role: sees no admin pages. */
export const member = {
	username: required('E2E_MEMBER_USERNAME'),
	password: required('E2E_MEMBER_PASSWORD')
};
/** Holds no role; links single sign-on in sso.spec.ts. */
export const linker = {
	username: required('E2E_LINKER_USERNAME'),
	password: required('E2E_LINKER_PASSWORD')
};
export const origin = required('E2E_ORIGIN');
/** The same UI on an origin of its own (scripts/ui-e2e.sh); auth.spec.ts signs in there. */
export const secondOrigin = process.env.E2E_SECOND_ORIGIN;
export const sessionCookie = '__Host-commsgun_session';

/**
 * Waits for the tenant's landing, wherever it is, back on app (the origin the sign-in started on, which a test's own
 * context can set), with a session; a test that cares asserts the landing itself.
 */
async function signedIn(page: Page, app: string) {
	await page.waitForURL(
		(url) => url.origin === app && url.pathname !== '/login' && !url.pathname.startsWith('/auth/')
	);
	expect((await page.context().cookies()).map((c) => c.name)).toContain(sessionCookie);
}

/** The page is where the app's home leads: '/', or where '/' redirects a signed-in person. */
export async function expectHome(page: Page, message?: string) {
	await signedIn(page, origin);
	const landed = page.url();
	await page.goto('/');
	expect(landed, message).toBe(page.url());
}

/** The session is username's, as /account says: the home page is the app's own, and need not name anyone. */
export async function expectSignedInAs(page: Page, username: string) {
	await page.goto('/account');
	await expect(page.getByText(`Signed in as ${username}`)).toBeVisible();
}

/**
 * Ends the session signed in on this page's context on the server, as Sign out does, and checks that the context is then
 * refused. Clearing the cookies alone leaves the session open, and with sessions.sliding an answer still in flight sets
 * its cookie again; ended, that cookie is refused.
 */
export async function endSession(page: Page) {
	const app = new URL(page.url()).origin;
	const out = await page.request.post(`${app}/logout`, { headers: { origin: app }, maxRedirects: 0 });
	expect(out.status()).toBe(303);
	const home = await page.request.get(`${app}/`, { maxRedirects: 0 });
	expect([home.status(), home.headers().location]).toEqual([303, '/login']);
}

export async function signIn(page: Page, who: { username: string; password: string }) {
	await page.goto('/login');
	const app = new URL(page.url()).origin;
	await page.getByLabel('Username').fill(who.username);
	await page.getByLabel('Password').fill(who.password);
	await page.getByRole('button', { name: 'Sign in', exact: true }).click();
	await signedIn(page, app);
}

/** A username no account holds, so a failed sign-in with it counts against no one else's limit. */
export const nobody = () => `e2e-${randomBytes(4).toString('hex')}`;

/** A role of api/acl/roles.yaml without tenantkit_users:manage, as scripts/ui-e2e.sh read it, if there is one. */
export const memberRole = process.env.E2E_MEMBER_ROLE || undefined;

/** Why a test that needs a role without user administration skips: roles.yaml declares none. */
export const memberRoleSkipReason = (): string | undefined =>
	memberRole === undefined
		? 'api/acl/roles.yaml: declare a role without tenantkit_users:manage to test people who are not administrators'
		: undefined;

/** The stub provider scripts/ui-e2e.sh starts (e2e/stub-issuer.ts). */
export const issuer = required('E2E_OIDC_ISSUER');

/**
 * People scripts/ui-e2e.sh linked to the provider with the API's admin CLI, holding no role: the users screen's single
 * sign-on actions are reached on viewed's row (views.ts), and admin.spec.ts changes and unlinks the other two.
 */
export const linked = {
	viewed: { username: required('E2E_LINKED_USERNAME'), subject: required('E2E_LINKED_SUBJECT') },
	withJs: required('E2E_UNLINK_USERNAME'),
	withoutJs: required('E2E_UNLINK_PLAIN_USERNAME')
};

/**
 * Someone the provider knows: its subject, the username it sends, and every group it lists; authTimeAgo (seconds)
 * dates their sign-in at the provider that long before the authorization, for a stale sign-in (auth_time).
 */
export type SsoPerson = { subject: string; username: string; groups: string[] | null; authTimeAgo?: number };

/** The group that gives role in this tenant. */
export const roleGroup = (role: string) => `commsgun-${role}`;

/** A person no account holds yet, in the groups given. */
export const ssoPerson = (...groups: string[]): SsoPerson => ({
	subject: `sub-${randomBytes(6).toString('hex')}`,
	username: nobody(),
	groups
});

/** Someone who signs in, in the groups given: external_accounts existing admits only the one made beforehand. */
export const ssoSigner = (...groups: string[]): SsoPerson => ({
	subject: required('E2E_SSO_SUBJECT'),
	username: required('E2E_SSO_USERNAME'),
	groups
});

/** The provider's next sign-in proves who. */
export async function atProvider(who: SsoPerson) {
	const res = await fetch(`${issuer}/e2e/next`, { method: 'POST', body: JSON.stringify(who) });
	expect(res.status).toBe(200);
}

/** The parameters of the last authorization request the provider received. */
export async function lastAuthorize(): Promise<Record<string, string>> {
	const res = await fetch(`${issuer}/e2e/last-authorize`);
	expect(res.status).toBe(200);
	return (await res.json()) as Record<string, string>;
}

export async function ssoSignIn(page: Page, who: SsoPerson) {
	await atProvider(who);
	await page.goto('/login');
	const app = new URL(page.url()).origin;
	await page.getByRole('button', { name: 'Sign in with single sign-on' }).click();
	await signedIn(page, app);
}

/**
 * Signs who in under an open page, as in another tab, whose page would also reload this one where the app has offline
 * screens.
 */
export async function signInUnder(page: Page, who: Parameters<typeof signIn>[1]) {
	const elsewhere = await page.context().browser()!.newContext({ baseURL: new URL(page.url()).origin });
	await signIn(await elsewhere.newPage(), who);
	await page.context().addCookies(await elsewhere.cookies());
	await elsewhere.close();
}

/**
 * Headers giving a test its own client address: the API limits failed sign-ins per address, so every test
 * that fails one on purpose uses this with a label no other test uses.
 */
export function ownAddress(label: string): Record<string, string> {
	const [a, b] = createHash('sha256').update(label).digest();
	return { 'x-forwarded-for': `198.18.${a}.${b}` };
}

const ADMIN_REASON =
	'api/acl/roles.yaml: give a role tenantkit_users:read and tenantkit_users:manage to test user administration';

/** Skips only on what the pages show: no Users entry and a 403 from /admin/roles, or a role
 * list whose admin role lacks the manage permission. Any other answer fails the calling test. */
export async function adminSkipReason(page: Page): Promise<string | undefined> {
	expect((await page.goto('/'))?.status()).toBe(200);
	await expect(page.getByRole('link', { name: 'Account', exact: true })).toBeVisible();
	const canRead = (await page.getByRole('link', { name: 'Users', exact: true }).count()) > 0;
	const res = await page.goto('/admin/roles');
	if (!canRead) {
		expect(res?.status(), 'no Users entry, so /admin/roles must refuse').toBe(403);
		return ADMIN_REASON;
	}
	expect(res?.status()).toBe(200);
	await expect(page.getByRole('heading', { level: 1, name: 'Roles' })).toBeVisible();
	const roles = page.getByRole('list', { name: 'Roles' });
	await expect(roles).toBeVisible();
	const admin = roles
		.getByRole('group')
		.filter({ has: page.getByText(personRole, { exact: true }) });
	await expect(admin).toHaveCount(1);
	const permissions = (await admin.getByRole('listitem').allTextContents()).map((p) => p.trim());
	return permissions.includes('tenantkit_users:manage') ? undefined : ADMIN_REASON;
}

/** A user's row on /admin/users: it says who they are and opens to what can be done. */
export const userRow = (page: Page, username: string) =>
	page
		.getByRole('list', { name: 'Users' })
		.getByRole('listitem')
		.filter({ has: page.getByText(username, { exact: true }) });

/** Opens that row unless it is open, as a person does with JavaScript or without. */
export async function openUserRow(page: Page, username: string) {
	await page.waitForLoadState('networkidle');
	const row = userRow(page, username);
	const action = row.getByRole('button', { name: /^(Disable|Enable) / });
	await expect(row).toHaveCount(1);
	if (!(await action.isVisible())) await row.locator('summary').click();
	await expect(action).toBeVisible();
	return row;
}

/** A token's row on /account/tokens. */
export const tokenRow = (page: Page, name: string) =>
	page
		.getByRole('list', { name: 'Access tokens' })
		.getByRole('listitem')
		.filter({ has: page.getByText(name, { exact: true }) });

/**
 * On /account/tokens: opens Create token in its sheet, and skips only when the page offers none and says that the
 * person's roles give no scope; any other answer fails the calling test.
 */
export async function tokenSkipReason(page: Page): Promise<string | undefined> {
	await expect(page.getByRole('heading', { level: 1, name: 'Access tokens' })).toBeVisible();
	const create = page.getByRole('link', { name: 'Create token', exact: true });
	const none = page.getByText('Your roles give no access that a token could carry.');
	await expect(create.or(none)).toBeVisible();
	if (await none.isVisible()) {
		return 'api/acl/roles.yaml: declare a scope under scopes: whose permissions the admin role holds to test access tokens';
	}
	await create.click();
	await expect(page.getByRole('dialog', { name: 'Create token' })).toBeVisible();
	return undefined;
}
