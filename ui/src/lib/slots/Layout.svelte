<script lang="ts">
	import type { Snippet } from 'svelte';
	import { invalidate } from '$app/navigation';
	import { page } from '$app/state';
	import { AppShell, type DrawerRoutes, type NavEntry } from '@hom3lab/tenant-kit-ui';

	// The shell around every signed-in page (routes/(app)), drawn by the kit's layout. It is handed the app's name, the
	// navigation (lib/nav.ts, then the kit's entries), the kit's pages a data-drawer link opens in a sheet, and the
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

	// The kit drops a sheet's kept answer as it opens since 1.10.0, but not while a load of the page is owed: this
	// covers that.
	$effect(() => {
		if ((page.state as { drawer?: unknown }).drawer) void invalidate(() => false, true);
	});
</script>

<AppShell {appName} {entries} {drawer}>
	{@render children()}
</AppShell>
