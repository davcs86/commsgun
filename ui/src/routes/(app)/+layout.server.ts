// tenantkit: generated, do not edit
import { redirect } from '@sveltejs/kit';
import { PermTenantkitUsersRead, auth } from '@hom3lab/tenant-kit-server';
import { server } from '../../lib/server/api.js';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async (event) => {
	const user = await event.locals.user;
	if (!user) redirect(303, '/login');
	return {
		user: { username: user.username, roles: user.roles },
		// Presentation only: the API refuses the admin pages' calls without the permission.
		permissions: user.permissions,
		canReadUsers: user.permissions.includes(PermTenantkitUsersRead),
		// Goes back with each action, so nothing is saved for somebody who has signed in since (hooks.server.ts).
		tenantkitPerson: await auth.personMark(event, server().api)
	};
};
