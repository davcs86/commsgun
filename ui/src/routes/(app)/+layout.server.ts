// tenantkit: generated, do not edit
import { redirect } from '@sveltejs/kit';
import { PermTenantkitUsersRead } from '@hom3lab/tenant-kit-server';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async ({ locals }) => {
	const user = await locals.user;
	if (!user) redirect(303, '/login');
	return {
		user: { username: user.username, roles: user.roles },
		// Presentation only: the API refuses the admin pages' calls without the permission.
		canReadUsers: user.permissions.includes(PermTenantkitUsersRead)
	};
};
