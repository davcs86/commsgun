// tenantkit: generated, do not edit
import { redirect } from '@sveltejs/kit';
import { server } from '../../../lib/server/api.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async (event) => {
	const { api, oidc } = server();
	if (!oidc) redirect(303, '/login?sso=unavailable');
	const outcome = await oidc.callback(event, api);
	if (outcome.ok) redirect(303, outcome.purpose === 'link' ? '/account?sso=linked' : outcome.to);
	// A tenant purpose's refusal goes back to the tenant's page, its reason added as sso=<reason>.
	if (outcome.to) redirect(303, outcome.to);
	redirect(303, `${outcome.purpose === 'link' ? '/account' : '/login'}?sso=${outcome.reason}`);
};
