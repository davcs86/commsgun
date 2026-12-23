<script lang="ts">
	import { Table } from '@hom3lab/tenant-kit-ui';
	import { byDay, clock } from '../time.js';
	import { channelLabel, errorLabel, stateLabel, type Message } from '../types.js';
	import { pageZone } from '../zone.svelte.js';
	import DayRow from './DayRow.svelte';
	import LocalTime from './LocalTime.svelte';
	import OutcomeSwatch from './OutcomeSwatch.svelte';
	import StateBadge from './StateBadge.svelte';
	import ZoneName from './ZoneName.svelte';

	// Cards on a phone, a table from 768 px up: both are in the page, and one of them is displayed.
	let {
		items,
		now,
		list
	}: {
		items: Message[];
		now: Date;
		/** The list's query, which each link carries so that the message's page can lead back to it. */
		list: string;
	} = $props();
	const id = $props.id();

	const zone = pageZone();
	const days = $derived(byDay(items, (m) => new Date(m.createdAt ?? 0), now, zone.current));
	const href = (m: Message) =>
		`/messages/${encodeURIComponent(m.id)}${list ? `?${new URLSearchParams({ list })}` : ''}`;
	// A message that bounced, drew a complaint or expired has its state as its error type.
	const error = (m: Message) =>
		m.errorType && m.errorType !== m.state ? errorLabel(m.errorType) : '';
	const appAndError = (m: Message) => [m.app, error(m)].filter(Boolean).join(' · ');
	const atDomain = ({ recipient }: Message) => {
		const at = recipient.lastIndexOf('@') + 1;
		return [recipient.slice(0, at), recipient.slice(at)];
	};
	const clockOnly = (d: Date, _now: Date, timeZone?: string) => clock(d, timeZone);
</script>

<div class="flex flex-col gap-4.5 md:hidden">
	{#each days as { day, items }, i (i)}
		<section aria-labelledby="{id}-{i}" class="flex flex-col gap-2">
			<h2 id="{id}-{i}" class="text-(length:--font-size-secondary-sm) font-(--control-weight)">
				{day}
			</h2>
			<ul class="flex flex-col rounded-(--radius-card-summary) border bg-card">
				{#each items as m (m.id)}
					<li class="border-b last:border-b-0">
						<a
							href={href(m)}
							data-testid="message"
							class="flex min-h-15 flex-col gap-1 px-3.5 py-2.5 text-card-foreground hover:bg-accent"
						>
							<span class="flex flex-wrap items-center justify-between gap-2">
								<span class="flex items-center gap-2">
									<OutcomeSwatch state={m.state} />
									<StateBadge state={m.state} />
									<span class="text-(length:--font-size-secondary) text-muted-foreground">
										{channelLabel(m.channel)}
									</span>
								</span>
								<span
									class="text-(length:--font-size-secondary) text-muted-foreground tabular-nums"
								>
									<LocalTime iso={m.createdAt ?? ''} format={clockOnly} />
								</span>
							</span>
							<span class="font-(--control-weight) wrap-anywhere">{m.recipient}</span>
							<span
								class="text-(length:--font-size-secondary) wrap-anywhere text-muted-foreground"
							>
								{appAndError(m)}
							</span>
						</a>
					</li>
				{/each}
			</ul>
		</section>
	{/each}
</div>

<div class="hidden overflow-hidden rounded-(--radius-card-summary) border bg-card md:block">
	<Table.Root label="Messages">
		<Table.Header>
			<Table.Row>
				<Table.Head>Time</Table.Head>
				<Table.Head>State</Table.Head>
				<Table.Head>Recipient</Table.Head>
				<Table.Head class="hidden xl:table-cell">App</Table.Head>
				<Table.Head class="hidden xl:table-cell">Attempts</Table.Head>
				<Table.Head class="hidden xl:table-cell">Error</Table.Head>
			</Table.Row>
		</Table.Header>
		{#each days as { day, items }, i (i)}
			<Table.Body>
				<DayRow {day} columns={3} class="xl:hidden" />
				<DayRow {day} columns={6} class="hidden xl:table-row" />
				{#each items as m (m.id)}
					{@const [local, domain] = atDomain(m)}
					<Table.Row data-testid="message-row">
						<Table.Cell class="py-1 tabular-nums">
							<LocalTime iso={m.createdAt ?? ''} format={clockOnly} />
						</Table.Cell>
						<Table.Cell class="py-1">
							<span class="flex items-center gap-2">
								<OutcomeSwatch state={m.state} space />
								{stateLabel(m.state)}
							</span>
						</Table.Cell>
						<Table.Cell class="w-full py-1 wrap-anywhere xl:w-1/2">
							<a
								href={href(m)}
								class="inline-flex min-h-(--target-min) items-center font-(--control-weight) hover:underline"
							>
								<!-- A long address breaks before its domain, so that the channel stays beside it.
								Not hidden, the break is a space in the link's name. -->
								<span>
									{local}<wbr aria-hidden="true" />{domain}
									<span class="font-normal text-muted-foreground">
										· {channelLabel(m.channel)}
									</span>
								</span>
							</a>
							<div class="pb-2 text-muted-foreground xl:hidden">{appAndError(m)}</div>
						</Table.Cell>
						<Table.Cell class="hidden py-1 xl:table-cell">{m.app}</Table.Cell>
						<Table.Cell class="hidden py-1 tabular-nums xl:table-cell">{m.attempts}</Table.Cell>
						<Table.Cell class="hidden min-w-28 py-1 xl:table-cell">{error(m)}</Table.Cell>
					</Table.Row>
				{/each}
			</Table.Body>
		{/each}
	</Table.Root>
</div>

<p class="text-(length:--font-size-meta) text-muted-foreground">Times are in <ZoneName /></p>
