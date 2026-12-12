// tenantkit: generated, do not edit
import { error, fail, redirect } from '@sveltejs/kit';
import { toHttpError } from '@hom3lab/tenant-kit-server';
import { passwordProblem } from '@hom3lab/tenant-kit-ui';
import { server } from '../../../../../lib/server/api.js';
import type { Actions, PageServerLoad } from './$types';

// Under AUTH_MODE oidc every user signs in through the provider: there is no password to give a new user.
const withPasswords = () => {
	if (!server().offer.password) error(404, 'Not Found');
};

export const load: PageServerLoad = async (event) => {
	withPasswords();
	try {
		const res = await server().api.forRequest(event).admin.listRoles({});
		return { roles: res.roles.map((r) => r.name) };
	} catch (err) {
		throw toHttpError(err);
	}
};

/** The field a refusal is about; none when the API refused the whole user. */
type Field = 'username' | 'password' | 'confirm';

const text = (form: FormData, name: string) => {
	const v = form.get(name);
	return typeof v === 'string' ? v : '';
};

export const actions: Actions = {
	// A refusal names its field and keeps the username and the roles, never the passwords; a created user goes
	// back to the list, which a sheet closes onto.
	create: async (event) => {
		withPasswords();
		const form = await event.request.formData();
		const username = text(form, 'username');
		const password = text(form, 'password');
		const roles = form.getAll('roles').filter((r) => typeof r === 'string');
		const refuse = (status: number, field: Field | undefined, message: string) =>
			fail(status, { action: 'create' as const, username, roles, field, message });
		if (!username) return refuse(400, 'username', 'Enter a username');
		const problem = passwordProblem(password, text(form, 'confirm'));
		if (problem) return refuse(400, problem.field, problem.message);
		try {
			await server().api.forRequest(event).admin.createUser({ username, password, roles });
		} catch (err) {
			const e = toHttpError(err);
			return refuse(e.status, undefined, e.body.message);
		}
		redirect(303, '/admin/users');
	}
};
