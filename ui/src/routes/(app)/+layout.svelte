<!-- tenantkit: generated, do not edit -->
<script lang="ts">
	import { drawerRoutes, navIcons, type NavEntry } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../lib/app.js';
	import { nav } from '../../lib/nav.js';
	import Layout from '../../lib/slots/Layout.svelte';

	let { data, children } = $props();

	const own: NavEntry[] = nav;
	const entries = $derived([
		...own.filter((e) => e.permission === undefined || data.permissions.includes(e.permission)),
		{ href: '/account', label: 'Account', icon: navIcons.account },
		...(data.canReadUsers
			? [
					{ href: '/admin/users', label: 'Users', icon: navIcons.users },
					{ href: '/admin/roles', label: 'Roles', icon: navIcons.roles }
				]
			: [])
	]);

	// The kit's own form pages only: drawerRoutes refuses optional and rest parameters, matchers and mixed segments,
	// which the app's own routes may use.
	const drawer = drawerRoutes(
		import.meta.glob([
			'./admin/users/new/+page.svelte',
			'./admin/users/\\[id\\]/password/+page.svelte',
			'./admin/users/\\[id\\]/relink/+page.svelte'
		]),
		'.'
	);
</script>

<!-- The app's shell (lib/slots/Layout.svelte): the kit's AppShell unless the app draws its own. -->
<Layout {appName} {entries} {drawer} user={data.user}>
	{@render children()}
</Layout>
