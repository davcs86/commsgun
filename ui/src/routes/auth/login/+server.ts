// tenantkit: generated, do not edit
import { redirect } from '@sveltejs/kit';
import { server } from '../../../lib/server/api.js';
import type { RequestHandler } from './$types';

// POST only: a form on /login starts it, so another site cannot. The callback returns to its next, the page asked for,
// when that is a path of this app outside /auth/, and to / otherwise.
export const POST: RequestHandler = async (event) => {
	const { oidc } = server();
	const to = oidc ? await oidc.start(event, 'login', event.url.searchParams.get('next')) : null;
	if (to === null) redirect(303, '/login?sso=unavailable');
	redirect(303, to, { external: true });
};
