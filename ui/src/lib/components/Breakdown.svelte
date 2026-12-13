<script lang="ts">
	import { Card } from '@hom3lab/tenant-kit-ui';
	import type { Count } from '../types.js';

	let { title, rows }: { title: string; rows: Count[] } = $props();
	const id = $props.id();
</script>

<Card.Root role="region" aria-labelledby={id}>
	<Card.Header>
		<Card.Title {id}>{title}</Card.Title>
	</Card.Header>
	<Card.Content>
		{#if rows.length > 0}
			<ul class="flex flex-col">
				{#each rows as row, i (i)}
					<li class="flex items-baseline justify-between gap-3 border-b py-2 last:border-b-0">
						<span class="min-w-0 wrap-anywhere">{row.key}</span>
						<span class="shrink-0 font-(--control-weight) tabular-nums">{row.count}</span>
					</li>
				{/each}
			</ul>
		{:else}
			<p class="text-muted-foreground">None in this range</p>
		{/if}
	</Card.Content>
</Card.Root>
