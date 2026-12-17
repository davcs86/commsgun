<!-- tenantkit: generated, do not edit -->
<script lang="ts">
	import { drawerRoutes } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../lib/app.js';
	import { nav } from '../../lib/nav.js';
	import Layout from '../../lib/slots/Layout.svelte';

	let { data, children } = $props();

	const entries = $derived([
		{ href: '/account', label: 'Account' },
		...(data.canReadUsers
			? [
					{ href: '/admin/users', label: 'Users' },
					{ href: '/admin/roles', label: 'Roles' }
				]
			: []),
		...nav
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
