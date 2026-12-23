<script lang="ts">
	import { page } from '$app/state';
	import { RANGES, toSearchParams, type Filters } from '../filters.js';
	import Chip from './Chip.svelte';
	import ChipRow from './ChipRow.svelte';

	let { filters }: { filters: Filters } = $props();
</script>

<ChipRow label="Range" items={RANGES}>
	{#snippet chip(range)}
		<Chip
			href="{page.url.pathname}?{toSearchParams({ ...filters, range })}"
			current={filters.range === range}
		>
			{range}
		</Chip>
	{/snippet}
</ChipRow>
