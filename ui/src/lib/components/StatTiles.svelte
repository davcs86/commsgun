<script lang="ts">
	import type { Totals } from '../types.js';

	let { totals }: { totals: Totals } = $props();
	const noteId = $props.id();

	const tiles = $derived([
		{ label: 'Delivered', value: totals.delivered },
		{ label: 'Sent', value: totals.sent },
		{ label: 'Queued', value: totals.queuedNow },
		{ label: 'Bounced', value: totals.bounced },
		{
			label: 'Failed',
			value: totals.failed + totals.expired,
			note: totals.expired > 0 ? `incl. ${totals.expired} expired` : undefined
		},
		{ label: 'Retries', value: totals.retries }
	]);
</script>

<div class="flex flex-col gap-1.5">
	<dl
		data-testid="stat-tiles"
		aria-describedby={noteId}
		class="grid grid-cols-3 gap-2 md:grid-cols-6 xl:grid-cols-3"
	>
		{#each tiles as tile (tile.label)}
			<div
				class="flex min-w-0 flex-col rounded-(--radius-card-item) border bg-card p-3 wrap-anywhere text-card-foreground"
			>
				<dt class="text-(length:--font-size-meta) text-muted-foreground">{tile.label}</dt>
				<dd class="text-(length:--font-size-section) font-heading tabular-nums">{tile.value}</dd>
				{#if tile.note}
					<dd class="text-(length:--font-size-meta) text-muted-foreground">{tile.note}</dd>
				{/if}
			</div>
		{/each}
	</dl>
	<p id={noteId} class="text-(length:--font-size-meta) text-muted-foreground">
		Sent = accepted by the provider; Delivered = confirmed later
	</p>
</div>
