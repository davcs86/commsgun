<script lang="ts">
	import { page } from '$app/state';
	import { toSearchParams, type Filters } from '../filters.js';
	import { channelLabel, errorLabel, stateLabel } from '../types.js';
	import Chip from './Chip.svelte';
	import ChipRow from './ChipRow.svelte';

	let {
		filters,
		active,
		clearHref
	}: { filters: Filters; active: [string, string][]; clearHref: string } = $props();

	const NAMES: Record<string, string> = {
		channel: 'message type',
		app: 'subscriber app',
		state: 'state',
		error_type: 'error type',
		sender: 'sender',
		recipient: 'recipient'
	};
	const TEXT: Record<string, (value: string) => string> = {
		channel: channelLabel,
		state: stateLabel,
		error_type: errorLabel
	};

	function without(param: string): string {
		const query = toSearchParams(filters);
		query.delete(param);
		return `${page.url.pathname}?${query}`;
	}
</script>

<ChipRow label="Active filters" items={[...active, null]}>
	{#snippet chip(filter)}
		{#if filter}
			{@const [param, value] = filter}
			<Chip href={without(param)}>
				<span class="min-w-0">{TEXT[param]?.(value) ?? value}</span>
				<span aria-hidden="true">×</span>
				<span class="sr-only">, remove the {NAMES[param]} filter</span>
			</Chip>
		{:else}
			<Chip href={clearHref}>Clear</Chip>
		{/if}
	{/snippet}
</ChipRow>
