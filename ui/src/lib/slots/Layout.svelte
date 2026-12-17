<script lang="ts">
	import type { Snippet } from 'svelte';
	import { AppShell, type DrawerRoutes, type NavEntry } from '@hom3lab/tenant-kit-ui';

	// The shell around every signed-in page (routes/(app)), drawn by the kit's layout. It is handed the app's name, the
	// navigation (the kit's entries, then lib/nav.ts), the kit's pages a data-drawer link opens in a sheet, and the
	// signed-in user. This default draws the kit's AppShell; draw the app's own here instead.
	let {
		appName,
		entries,
		drawer,
		children
	}: {
		appName: string;
		entries: NavEntry[];
		drawer?: DrawerRoutes;
		user: { username: string; roles: string[] };
		children: Snippet;
	} = $props();
</script>

<AppShell {appName} {entries} {drawer}>
	{@render children()}
</AppShell>
