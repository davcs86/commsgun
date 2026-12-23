import { onMount } from 'svelte';

/** The zone a component writes its times in: UTC, as the server does, until it is mounted, then the browser's. */
export function pageZone(): { readonly current: string | undefined } {
	let zone = $state<string | undefined>('UTC');
	onMount(() => {
		zone = undefined;
	});
	return {
		get current() {
			return zone;
		}
	};
}
