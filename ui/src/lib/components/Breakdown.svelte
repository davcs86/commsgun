<script lang="ts">
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
	import { Card } from '@hom3lab/tenant-kit-ui';
	import type { Count } from '../types.js';

	let {
		title,
		description,
		rows,
		label = (key) => key,
		href
	}: {
		title: string;
		/** What the numbers count. */
		description: string;
		rows: Count[];
		label?: (key: string) => string;
		/** Where the messages of a row are; without it the rows are text. */
		href?: (key: string) => string;
	} = $props();
	const id = $props.id();
</script>

{#snippet content(row: Count)}
	<span class="min-w-0 flex-1 wrap-anywhere">{label(row.key)}</span>
	<span class="shrink-0 font-(--control-weight) tabular-nums">{row.count}</span>
{/snippet}

<Card.Root role="region" aria-labelledby={id}>
	<Card.Header>
		<Card.Title {id}>{title}</Card.Title>
		<Card.Description>{description}</Card.Description>
	</Card.Header>
	<Card.Content>
		{#if rows.length > 0}
			<ul class="flex flex-col">
				{#each rows as row, i (i)}
					<li class="border-b last:border-b-0">
						{#if href}
							<a
								href={href(row.key)}
								class="-mx-3.5 flex min-h-(--target-min) items-center gap-3 px-3.5 py-2 hover:bg-accent"
							>
								{@render content(row)}
								<ChevronRightIcon
									aria-hidden="true"
									class="size-4 shrink-0 text-muted-foreground"
								/>
							</a>
						{:else}
							<div class="flex items-baseline gap-3 py-2">{@render content(row)}</div>
						{/if}
					</li>
				{/each}
			</ul>
		{:else}
			<p class="text-muted-foreground">None in this range</p>
		{/if}
	</Card.Content>
</Card.Root>
