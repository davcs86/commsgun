<!-- tenantkit: generated, do not edit -->
<script lang="ts">
	import { AppShell, drawerRoutes } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../lib/app.js';
	import { nav } from '../../lib/nav.js';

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

<AppShell {appName} {entries} {drawer}>
	{@render children()}
</AppShell>
