<script lang="ts">
	import { onMount } from 'svelte';
	import { Card, Collapsible, Table } from '@hom3lab/tenant-kit-ui';
	import { OUTCOMES, OUTCOME_LABELS, buckets, emptyText, type Outcome } from '../outcomes.js';
	import { bucketLabel } from '../time.js';
	import type { Stats } from '../types.js';
	import ZoneName from './ZoneName.svelte';

	let { stats }: { stats: Stats } = $props();
	const id = $props.id();

	// Category hues (COMPONENTS §11, §12), defined beside the palette in routes/layout.css.
	const FILL: Record<Outcome, string> = {
		delivered: 'fill-(--outcome-delivered)',
		complained: 'fill-(--outcome-complained)',
		bounced: 'fill-(--outcome-bounced)',
		failed: 'fill-(--outcome-failed)',
		expired: 'fill-(--outcome-expired)'
	};
	const SWATCH: Record<Outcome, string> = {
		delivered: 'bg-(--outcome-delivered)',
		complained: 'bg-(--outcome-complained)',
		bounced: 'bg-(--outcome-bounced)',
		failed: 'bg-(--outcome-failed)',
		expired: 'bg-(--outcome-expired)'
	};

	let hydrated = $state(false);
	onMount(() => {
		hydrated = true;
	});

	const data = $derived(buckets(stats));
	const empty = $derived(emptyText(stats.totals));
	const summary = $derived(
		`Outcomes per bucket: ${OUTCOMES.map((k) => `${OUTCOME_LABELS[k]} ${stats.totals[k]}`).join(', ')}`
	);
	// Before hydration the server renders UTC; then the browser's zone.
	const label = (t: number) =>
		bucketLabel(new Date(t), stats.bucketSeconds, hydrated ? undefined : 'UTC');

	const peak = $derived(Math.max(1, ...data.map((b) => OUTCOMES.reduce((s, k) => s + b[k], 0))));
	const bars = $derived(
		data.flatMap((b, i) => {
			let y = 100;
			return OUTCOMES.filter((k) => b[k] > 0).map((k) => {
				const h = (b[k] / peak) * 100;
				y -= h;
				return { key: `${i}-${k}`, x: i + 0.1, y, h, outcome: k };
			});
		})
	);
	const ticks = $derived(
		data.length === 0
			? []
			: [...new Set([0, Math.floor((data.length - 1) / 2), data.length - 1])].map((i) => data[i].t)
	);
	const rows = $derived(data.filter((b) => OUTCOMES.some((k) => b[k] > 0)));
</script>

<Card.Root role="region" aria-labelledby={id}>
	<Card.Header>
		<Card.Title {id}>Outcomes</Card.Title>
	</Card.Header>
	<Card.Content data-testid="outcome-chart" class="flex flex-col gap-3">
		{#if empty || data.length === 0}
			<p class="py-8 text-center text-muted-foreground">{empty ?? 'No messages in this range'}</p>
		{:else}
			<div>
				<svg
					role="img"
					aria-label={summary}
					viewBox="0 0 {data.length} 100"
					preserveAspectRatio="none"
					class="block h-40 w-full border-b"
				>
					{#each bars as bar (bar.key)}
						<rect x={bar.x} y={bar.y} width="0.8" height={bar.h} class={FILL[bar.outcome]} />
					{/each}
				</svg>
				<div
					aria-hidden="true"
					class="mt-1 flex justify-between gap-2 text-(length:--font-size-meta-sm) text-muted-foreground tabular-nums"
				>
					{#each ticks as t (t)}<span>{label(t)}</span>{/each}
				</div>
			</div>
			<p class="text-(length:--font-size-meta) text-muted-foreground">Times in <ZoneName /></p>
			<ul
				aria-label="Totals"
				class="flex flex-wrap gap-x-4 gap-y-1 text-(length:--font-size-meta) text-muted-foreground"
			>
				{#each OUTCOMES as k (k)}
					<li class="flex items-center gap-1.5">
						<span aria-hidden="true" class="size-2.5 rounded-xs {SWATCH[k]}"></span>
						{OUTCOME_LABELS[k]}
						<span class="font-(--control-weight) text-foreground tabular-nums">
							{stats.totals[k]}
						</span>
					</li>
				{/each}
			</ul>
			<Collapsible.Root>
				<Collapsible.Trigger>Chart data</Collapsible.Trigger>
				<Collapsible.Content>
					<Table.Root label="Outcomes per bucket">
						<Table.Header>
							<Table.Row>
								<Table.Head>Bucket</Table.Head>
								{#each OUTCOMES as k (k)}<Table.Head>{OUTCOME_LABELS[k]}</Table.Head>{/each}
							</Table.Row>
						</Table.Header>
						<Table.Body>
							{#each rows as b (b.t)}
								<Table.Row>
									<Table.Head scope="row">{label(b.t)}</Table.Head>
									{#each OUTCOMES as k (k)}
										<Table.Cell class="tabular-nums">{b[k]}</Table.Cell>
									{/each}
								</Table.Row>
							{/each}
						</Table.Body>
					</Table.Root>
				</Collapsible.Content>
			</Collapsible.Root>
		{/if}
	</Card.Content>
</Card.Root>
