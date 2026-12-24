// tenantkit: generated, do not edit
import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';

const headers = { 'cache-control': 'no-store' };

// Who is signed in now, for loadAgain(load) before a sheet's own list loads. The 401 is answered here too:
// ui.public_paths can admit an anonymous visitor to this path. An API that is down or slow is 503 (locals.user), never 401.
export const GET: RequestHandler = async ({ locals }) => {
	const user = await locals.user;
	if (user === null) return new Response(null, { status: 401, headers });
	return json({ username: user.username }, { headers });
};
