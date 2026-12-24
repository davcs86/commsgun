// tenantkit: generated, do not edit
import { error, fail, redirect } from '@sveltejs/kit';
import { toHttpError } from '@hom3lab/tenant-kit-server';
import { passwordProblems, type PasswordProblem } from '@hom3lab/tenant-kit-ui';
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
	// A reset goes back to the list, which a sheet closes onto; a refusal names its fields, or none when the API refused
	// the whole reset, and never sends the passwords back.
	default: async (event) => {
		withPasswords();
		const form = await event.request.formData();
		const password = text(form, 'password');
		const refuse = (status: number, errors: PasswordProblem[], message?: string) =>
			fail(status, { action: 'resetPassword' as const, errors, message });
		const errors = passwordProblems(password, text(form, 'confirm'));
		if (errors.length > 0) return refuse(400, errors);
		try {
			await server()
				.api.forRequest(event)
				.admin.resetPassword({ userId: event.params.id, password });
		} catch (err) {
			const e = toHttpError(err);
			return refuse(e.status, [], e.body.message);
		}
		// With JavaScript (SvelteKit's header) savedAs says it; without it the list does.
		redirect(303, event.request.headers.has('x-sveltekit-action') ? '/admin/users' : '/admin/users?saved=reset');
	}
};
