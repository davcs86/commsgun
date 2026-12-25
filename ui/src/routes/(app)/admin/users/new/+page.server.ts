// tenantkit: generated, do not edit
import { error, fail, redirect } from '@sveltejs/kit';
import { toHttpError } from '@hom3lab/tenant-kit-server';
import { passwordProblems, type FormError } from '@hom3lab/tenant-kit-ui';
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
		return { roles: res.roles.map(({ name, description }) => ({ name, description })) };
	} catch (err) {
		throw toHttpError(err);
	}
};

// toHttpError's words for a name in use: the one conflict that is about a field.
const NAME_TAKEN = 'That name is already taken';

const text = (form: FormData, name: string) => {
	const v = form.get(name);
	return typeof v === 'string' ? v : '';
};

export const actions: Actions = {
	// A refusal names its fields (their ids on the page), or none when the API refused the whole user, and keeps the
	// username and the roles, never the passwords; a created user goes back to the list, which a sheet closes onto.
	create: async (event) => {
		withPasswords();
		const form = await event.request.formData();
		const username = text(form, 'username');
		const password = text(form, 'password');
		const roles = form.getAll('roles').filter((r) => typeof r === 'string');
		const refuse = (status: number, errors: FormError[], message?: string) =>
			fail(status, { action: 'create' as const, username, roles, errors, message });
		const errors: FormError[] = passwordProblems(password, text(form, 'confirm'));
		if (!username) errors.unshift({ field: 'username', message: 'Enter a username' });
		if (errors.length > 0) return refuse(400, errors);
		try {
			await server().api.forRequest(event).admin.createUser({ username, password, roles });
		} catch (err) {
			const e = toHttpError(err);
			if (e.body.message === NAME_TAKEN) {
				return refuse(e.status, [{ field: 'username', message: 'That username is already taken' }]);
			}
			return refuse(e.status, [], e.body.message);
		}
		// With JavaScript (SvelteKit's header) savedAs says it; without it the list does.
		redirect(303, event.request.headers.has('x-sveltekit-action') ? '/admin/users' : '/admin/users?saved=added');
	}
};
