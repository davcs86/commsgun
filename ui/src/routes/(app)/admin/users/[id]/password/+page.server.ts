// tenantkit: generated, do not edit
import { error, fail, redirect } from '@sveltejs/kit';
import { toHttpError } from '@hom3lab/tenant-kit-server';
import { passwordProblem } from '@hom3lab/tenant-kit-ui';
import { server } from '../../../../../../lib/server/api.js';
import type { Actions, PageServerLoad } from './$types';

// The list contract has no cursor and no lookup by id: the user is found among the first this many, as the list
// page shows them.
const LIST_LIMIT = 100;

// Under AUTH_MODE oidc every user signs in through the provider: there is no password to reset.
const withPasswords = () => {
	if (!server().offer.password) error(404, 'Not Found');
};

export const load: PageServerLoad = async (event) => {
	withPasswords();
	let users;
	try {
		users = (await server().api.forRequest(event).admin.listUsers({ limit: LIST_LIMIT })).users;
	} catch (err) {
		throw toHttpError(err);
	}
	const user = users.find((u) => u.id === event.params.id);
	if (!user) error(404, 'Not Found');
	return { user: { id: user.id, username: user.username } };
};

const text = (form: FormData, name: string) => {
	const v = form.get(name);
	return typeof v === 'string' ? v : '';
};

export const actions: Actions = {
	// A reset goes back to the list, which a sheet closes onto; a refusal never sends the passwords back.
	default: async (event) => {
		withPasswords();
		const form = await event.request.formData();
		const password = text(form, 'password');
		const problem = passwordProblem(password, text(form, 'confirm'));
		if (problem) return fail(400, { action: 'resetPassword' as const, message: problem.message });
		try {
			await server()
				.api.forRequest(event)
				.admin.resetPassword({ userId: event.params.id, password });
		} catch (err) {
			const e = toHttpError(err);
			return fail(e.status, { action: 'resetPassword' as const, message: e.body.message });
		}
		redirect(303, '/admin/users');
	}
};
