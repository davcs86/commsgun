// tenantkit: generated, do not edit
import { error, fail, redirect } from '@sveltejs/kit';
import { toHttpError } from '@hom3lab/tenant-kit-server';
import type { FormError } from '@hom3lab/tenant-kit-ui';
import { server } from '../../../../../../lib/server/api.js';
import type { Actions, PageServerLoad } from './$types';

// The list contract has no cursor and no lookup by id: the user is found among the first this many, as the list
// page shows them.
const LIST_LIMIT = 100;

// The provider's issuer as the UI is configured with it: a user signs in through the provider when their identity's
// issuer is this one. Without it (AUTH_MODE local) there is no single sign-on to change here.
const ssoIssuer = () => {
	const issuer = server().env.oidcIssuer;
	if (!issuer) error(404, 'Not Found');
	return issuer;
};

export const load: PageServerLoad = async (event) => {
	const issuer = ssoIssuer();
	let users;
	try {
		users = (await server().api.forRequest(event).admin.listUsers({ limit: LIST_LIMIT })).users;
	} catch (err) {
		throw toHttpError(err);
	}
	const user = users.find((u) => u.id === event.params.id && u.source === issuer);
	if (!user) error(404, 'Not Found');
	return { user: { id: user.id, username: user.username } };
};

const text = (form: FormData, name: string) => {
	const v = form.get(name);
	return typeof v === 'string' ? v : '';
};

export const actions: Actions = {
	// A change goes back to the list, which a sheet closes onto; a refusal keeps the subject, and names the field when it
	// is about it. The subject is sent as given: the provider's is compared byte for byte. The roles stay (RelinkIdentity).
	default: async (event) => {
		const issuer = ssoIssuer();
		const form = await event.request.formData();
		const subject = text(form, 'subject');
		const refuse = (status: number, errors: FormError[], message?: string) =>
			fail(status, { action: 'relink' as const, subject, errors, message });
		if (!subject) return refuse(400, [{ field: 'subject', message: 'Enter the new subject' }]);
		try {
			await server()
				.api.forRequest(event)
				.admin.relinkIdentity({ userId: event.params.id, issuer, subject });
		} catch (err) {
			const e = toHttpError(err);
			if (e.status === 409) {
				return refuse(409, [
					{ field: 'subject', message: 'Another user already signs in with that subject' }
				]);
			}
			return refuse(
				e.status,
				[],
				e.status === 404 ? 'This user no longer signs in with single sign-on' : e.body.message
			);
		}
		// With JavaScript (SvelteKit's header) savedAs says it; without it the list does.
		redirect(303, event.request.headers.has('x-sveltekit-action') ? '/admin/users' : '/admin/users?saved=relinked');
	}
};
