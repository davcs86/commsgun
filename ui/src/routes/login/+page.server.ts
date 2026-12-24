// tenantkit: generated, do not edit
import { fail, isHttpError, redirect } from '@sveltejs/kit';
import { auth, safeReturnTo, sessionCookie } from '@hom3lab/tenant-kit-server';
import { SENTENCES } from '@hom3lab/tenant-kit-ui';
import { appName } from '../../lib/app.js';
import { server } from '../../lib/server/api.js';
import type { Actions, PageServerLoad } from './$types';

// Each reason the single sign-on callback sends back here, as the person reads it.
const SSO_MESSAGES: Record<string, string> = {
	no_access: 'This account may not sign in here: it holds no role here, or it is disabled.',
	unavailable: 'Single sign-on is not available right now, try again later',
	no_groups:
		'Single sign-on did not say which groups you are in, so you cannot be signed in. Ask an administrator.',
	session_ended: 'Your session ended, sign in again',
	retry: 'That sign-in was interrupted or replaced by another one. Sign in again.',
	failed: 'Single sign-on failed, try again'
};

// A colliding username can be linked only by its owner signing in with the password, or else by an operator.
const linkRequired = (password: boolean) =>
	password
		? 'An account with this username already exists. Sign in with its password, then link single sign-on on your account page.'
		: 'An account with this username already exists. Ask an administrator to link your single sign-on account to it.';

export const load: PageServerLoad = ({ url }) => {
	const { offer } = server();
	const reason = url.searchParams.get('sso');
	return {
		offer,
		message:
			reason === null
				? undefined
				: reason === 'link_required'
					? linkRequired(offer.password)
					: (SSO_MESSAGES[reason] ?? SSO_MESSAGES.failed)
	};
};

export const actions: Actions = {
	default: async (event) => {
		if (!server().offer.password) return fail(403, { message: 'Sign in with single sign-on', username: '' });
		const form = await event.request.formData();
		const username = form.get('username');
		const password = form.get('password');
		// Without JavaScript the page renders this answer: the username is kept, the password never sent back.
		if (typeof username !== 'string' || !username || typeof password !== 'string' || !password) {
			return fail(400, {
				errors: {
					username: username ? undefined : 'Enter your username',
					password: password ? undefined : 'Enter your password'
				},
				username: typeof username === 'string' ? username : ''
			});
		}
		const previous = sessionCookie.read(event.cookies, appName);
		try {
			await auth.signIn(event, server().api, { username, password });
		} catch (err) {
			if (!isHttpError(err)) throw err;
			const message =
				err.status === 401
					? SENTENCES.wrongCredentials
					: err.status === 503 || err.status === 504
						? SENTENCES.serverError
						: err.body.message;
			return fail(err.status, { message, username });
		}
		// Only a successful sign-in replaces the browser's session; ending the old one is best effort.
		if (previous !== undefined) {
			await server()
				.api.forService(event)
				.session.signOut({ sessionToken: previous })
				.catch(() => {});
		}
		// Back to the page asked for (next, from hooks.server.ts), only if it is a path of this app outside /auth/.
		redirect(303, safeReturnTo(event.url.searchParams.get('next'), server().env.origin));
	}
};
