// tenantkit: generated, do not edit
import { fail } from '@sveltejs/kit';
import { lastManagerRefused, toHttpError, type Clients } from '@hom3lab/tenant-kit-server';
import { server } from '../../../../lib/server/api.js';
import type { Actions, PageServerLoad, RequestEvent } from './$types';

// The list contract has no cursor: the page shows at most this many users.
const LIST_LIMIT = 100;

// What a page of its own saved without JavaScript, by the word its redirect carries: never text from the address.
const SAVED = new Map([
	['added', 'User added'],
	['reset', 'Password reset'],
	['relinked', 'Single sign-on changed'],
]);

export const load: PageServerLoad = async (event) => {
	const { admin } = server().api.forRequest(event);
	const ssoIssuer = server().env.oidcIssuer;
	try {
		const [users, roles] = await Promise.all([
			admin.listUsers({ limit: LIST_LIMIT }),
			admin.listRoles({})
		]);
		return {
			users: users.users.map(({ id, username, roles, disabled, source }) => ({
				id,
				username,
				roles,
				disabled,
				// Signs in through the provider: Unlink and Change single sign-on are offered.
				sso: source === ssoIssuer
			})),
			roles: roles.roles.map(({ name, description }) => ({ name, description })),
			saved: SAVED.get(event.url.searchParams.get('saved') ?? ''),
			// Without local passwords every user signs in through the provider or the directory: no password and
			// no assigned role.
			localAccounts: server().offer.password
		};
	} catch (err) {
		throw toHttpError(err);
	}
};

const text = (form: FormData, name: string) => {
	const v = form.get(name);
	return typeof v === 'string' ? v : '';
};

type Action = 'disable' | 'enable' | 'assign' | 'revoke' | 'unlink';

/**
 * Runs one admin call for the action and answers with its outcome, naming the action and the user, so the page shows
 * it with that action, with JavaScript or without; the API's own text never reaches the page.
 */
async function attempt(
	event: RequestEvent,
	action: Action,
	call: (admin: Clients['admin'], id: string, form: FormData) => Promise<unknown>
) {
	const form = await event.request.formData();
	const id = text(form, 'id');
	try {
		await call(server().api.forRequest(event).admin, id, form);
	} catch (err) {
		if (lastManagerRefused(err)) return fail(409, { action, id, lockedOut: true });
		const e = toHttpError(err);
		return fail(e.status, { action, id, message: e.body.message });
	}
	return { action, id };
}

// Add user and Reset password are their own pages (new/ and [id]/password/), which open over this one in a sheet.
// So is Change single sign-on ([id]/relink/), for a user who signs in through the provider.
export const actions: Actions = {
	disable: (event) =>
		attempt(event, 'disable', (admin, userId) => admin.setUserDisabled({ userId, disabled: true })),
	enable: (event) =>
		attempt(event, 'enable', (admin, userId) => admin.setUserDisabled({ userId, disabled: false })),
	assign: (event) =>
		attempt(event, 'assign', (admin, userId, form) =>
			admin.assignRole({ userId, role: text(form, 'role') })
		),
	revoke: (event) =>
		attempt(event, 'revoke', (admin, userId, form) =>
			admin.revokeRole({ userId, role: text(form, 'role') })
		),
	// Unlinking cannot be undone, so it is confirmed first: with JavaScript in a dialog, which posts confirmed=yes;
	// without it, a post without confirmed comes back asking, naming the user. The issuer is the provider's, as the
	// UI is configured with it, never the form's.
	unlink: async (event) => {
		const form = await event.request.formData();
		const id = text(form, 'id');
		const confirm = { id, username: text(form, 'username') || id };
		if (!id) return fail(400, { action: 'unlink' as const, id, message: 'No user was chosen' });
		if (form.get('confirmed') !== 'yes') return { action: 'unlink' as const, id, confirm };
		const issuer = server().env.oidcIssuer;
		if (!issuer) {
			return fail(409, { action: 'unlink' as const, id, message: 'Single sign-on is not set up', confirm });
		}
		try {
			await server().api.forRequest(event).admin.unlinkIdentity({ userId: id, issuer });
		} catch (err) {
			if (lastManagerRefused(err)) return fail(409, { action: 'unlink' as const, id, lockedOut: true });
			const e = toHttpError(err);
			return fail(e.status, { action: 'unlink' as const, id, message: e.body.message, confirm });
		}
		return { action: 'unlink' as const, id, unlinked: confirm.username };
	}
};
