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
	await page.getByRole('button', { name: 'Sign in with SSO' }).click();
	await signedIn(page, app);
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

/** Skips only on what the pages show: no Users entry and a 403 from /admin/roles, or a roles table whose
 * admin role lacks the manage permission. Any other answer fails the calling test. */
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
	await expect(page.getByRole('table', { name: 'Roles' })).toBeVisible();
	const admin = page
		.getByRole('row')
		.filter({ has: page.getByRole('rowheader', { name: personRole, exact: true }) });
	await expect(admin).toHaveCount(1);
	const permissions = (await admin.getByRole('listitem').allTextContents()).map((p) => p.trim());
	return permissions.includes('tenantkit_users:manage') ? undefined : ADMIN_REASON;
}

/**
 * On /account/tokens: opens New token in its sheet and skips only when the scope list there renders empty; any other
 * answer fails the calling test.
 */
export async function tokenSkipReason(page: Page): Promise<string | undefined> {
	await expect(page.getByRole('heading', { level: 1, name: 'Access tokens' })).toBeVisible();
	await page.getByRole('link', { name: 'New token', exact: true }).click();
	const sheet = page.getByRole('dialog', { name: 'New access token' });
	await expect(sheet).toBeVisible();
	const scopes = sheet.getByRole('group', { name: 'Scopes' });
	await expect(scopes).toBeVisible();
	return (await scopes.getByRole('checkbox').count()) === 0
		? 'api/acl/roles.yaml: declare a scope under scopes: whose permissions the admin role holds to test access tokens'
		: undefined;
}
