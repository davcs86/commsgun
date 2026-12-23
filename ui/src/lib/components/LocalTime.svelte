<script lang="ts">
	import { shortTime } from '../time.js';
	import { pageZone } from '../zone.svelte.js';

	let {
		iso,
		format = shortTime
	}: { iso: string; format?: (d: Date, now: Date, timeZone?: string) => string } = $props();

	const zone = pageZone();
	const date = $derived(new Date(iso));
</script>

{#if Number.isNaN(date.getTime())}
	<span>unknown</span>
{:else}
	<time datetime={date.toISOString()} data-testid="utc-time">
		{format(date, new Date(), zone.current)}
	</time>
{/if}
