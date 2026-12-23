<script lang="ts">
	import { page } from '$app/state';
	import { toSearchParams, type Filters } from '../filters.js';
	import { STATE_LABELS, type State } from '../types.js';
	import Chip from './Chip.svelte';
	import ChipRow from './ChipRow.svelte';

	let { filters }: { filters: Filters } = $props();

	// What went wrong first: that is what the list is searched for.
	const CHOICES: (State | undefined)[] = [
		undefined,
		'failed',
		'bounced',
		'complained',
		'expired',
		'queued',
		'sending',
		'sent',
		'delivered'
	];
</script>

<ChipRow label="State" items={CHOICES}>
	{#snippet chip(state)}
		<Chip
			href="{page.url.pathname}?{toSearchParams({ ...filters, state })}"
			current={filters.state === state}
		>
			{state ? STATE_LABELS[state] : 'Any state'}
		</Chip>
	{/snippet}
</ChipRow>
