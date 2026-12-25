<script lang="ts">
	import { Card, Collapsible, Table, clock } from '@hom3lab/tenant-kit-ui';
	import { DAY_SECONDS } from '../constants.js';
	import { OUTCOMES, buckets, emptyText, type Bucket, type Outcome } from '../outcomes.js';
	import { barText, bucketLabel, byDay, dayTime, zoneName } from '../time.js';
	import { STATE_LABELS, type Stats } from '../types.js';
	import { pageZone } from '../zone.svelte.js';
	import DayRow from './DayRow.svelte';
	import OutcomeSwatch from './OutcomeSwatch.svelte';

	let { stats, now }: { stats: Stats; now: Date } = $props();
	const id = $props.id();

	// Category hues (COMPONENTS §11, §12), defined beside the palette in routes/layout.css.
	const FILL: Record<Outcome, string> = {
		delivered: 'fill-(--outcome-delivered)',
		complained: 'fill-(--outcome-complained)',
		bounced: 'fill-(--outcome-bounced)',
		failed: 'fill-(--outcome-failed)',
		expired: 'fill-(--outcome-expired)'
	};

	const zone = pageZone();
	const data = $derived(buckets(stats));
	const empty = $derived(emptyText(stats.totals));
	const bar = $derived(barText(stats.bucketSeconds));
	const summary = $derived(
		`Outcomes per ${bar}: ${OUTCOMES.map((k) => `${STATE_LABELS[k]} ${stats.totals[k]}`).join(', ')}`
	);
	const range = $derived((Date.parse(stats.to) - Date.parse(stats.from)) / 1000);
	const daily = $derived(stats.bucketSeconds >= DAY_SECONDS);
	const label = (t: number) =>
		bucketLabel(new Date(t), stats.bucketSeconds, range, now, zone.current);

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
	// The first, the middle and the last bar; a range of 24 hours ends on another day than it starts.
	const ticks = $derived(
		data.length === 0
			? []
			: [...new Set([0, Math.floor((data.length - 1) / 2), data.length - 1])].map((i) => {
					const edge = i === 0 || i === data.length - 1;
					return range === DAY_SECONDS && edge
						? dayTime(new Date(data[i].t), now, zone.current)
						: label(data[i].t);
				})
	);
	const rows = $derived(data.filter((b) => OUTCOMES.some((k) => b[k] > 0)));
	const inWords = (b: Bucket) =>
		OUTCOMES.filter((k) => b[k] > 0)
			.map((k) => `${b[k]} ${k}`)
			.join(', ');
</script>

{#snippet tableRows(of: Bucket[], time: (t: number) => string)}
	{#each of as b (b.t)}
		<Table.Row>
			<Table.Head scope="row" class="tabular-nums">{time(b.t)}</Table.Head>
			<Table.Cell class="w-full wrap-anywhere">{inWords(b)}</Table.Cell>
		</Table.Row>
	{/each}
{/snippet}

<Card.Root role="region" aria-labelledby={id}>
	<Card.Header>
		<Card.Title {id}>Outcomes</Card.Title>
		<Card.Description>
			Messages per {bar}, {daily ? 'days in UTC' : zoneName(zone.current)}
		</Card.Description>
	</Card.Header>
	<Card.Content data-testid="outcome-chart" class="flex flex-col gap-3">
		{#if empty || data.length === 0}
			<p class="py-8 text-center text-muted-foreground">{empty ?? 'No messages in this range'}</p>
		{:else}
			<div
				class="grid grid-cols-[auto_minmax(0,1fr)] gap-x-2 text-(length:--font-size-meta-sm) text-muted-foreground tabular-nums"
			>
				<div aria-hidden="true" class="flex flex-col items-end justify-between leading-none">
					<span>{peak}</span>
					<span>0</span>
				</div>
				<svg
					role="img"
					aria-label={summary}
					viewBox="0 0 {data.length} 100"
					preserveAspectRatio="none"
					class="block h-40 w-full border-y"
				>
					{#each bars as bar (bar.key)}
						<rect x={bar.x} y={bar.y} width="0.8" height={bar.h} class={FILL[bar.outcome]} />
					{/each}
				</svg>
				<!-- With large text on a phone there is room for the two ends only. -->
				<div aria-hidden="true" class="@container col-start-2 mt-1">
					<div class="flex justify-between gap-2">
						{#each ticks as tick, i (i)}
							<span class={ticks.length === 3 && i === 1 ? '@max-[14rem]:hidden' : undefined}>
								{tick}
							</span>
						{/each}
					</div>
				</div>
			</div>
			<ul
				aria-label="Totals"
				class="flex flex-wrap gap-x-4 gap-y-1 text-(length:--font-size-meta) text-muted-foreground"
			>
				{#each OUTCOMES as k (k)}
					<li class="flex items-center gap-1.5">
						<OutcomeSwatch state={k} />
						{STATE_LABELS[k]}
						<span class="font-(--control-weight) text-foreground tabular-nums">
							{stats.totals[k]}
						</span>
					</li>
				{/each}
			</ul>
			<Collapsible.Root>
				<Collapsible.Trigger>Chart data</Collapsible.Trigger>
				<Collapsible.Content>
					<Table.Root label="Outcomes per {bar}">
						<Table.Header>
							<Table.Row>
								<Table.Head>Time</Table.Head>
								<Table.Head>Outcomes</Table.Head>
							</Table.Row>
						</Table.Header>
						{#if daily}
							<Table.Body>{@render tableRows(rows, label)}</Table.Body>
						{:else}
							{#each byDay(rows, (b) => new Date(b.t), now, zone.current) as group, i (i)}
								<Table.Body>
									<DayRow day={group.day} columns={2} />
									{@render tableRows(group.items, (t) => clock(new Date(t), zone.current))}
								</Table.Body>
							{/each}
						{/if}
					</Table.Root>
				</Collapsible.Content>
			</Collapsible.Root>
		{/if}
	</Card.Content>
</Card.Root>
