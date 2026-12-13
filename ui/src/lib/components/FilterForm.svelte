<script lang="ts">
	import { afterNavigate, goto } from '$app/navigation';
	import { page } from '$app/state';
	import { Button, Collapsible, Field, Input } from '@hom3lab/tenant-kit-ui';
	import {
		CHANNELS,
		STATES,
		activeFilterCount,
		parseFilters,
		toSearchParams,
		type Filters
	} from '../filters.js';
	import { CHANNEL_LABELS, type Facets, type Section } from '../types.js';
	import ApiError from './ApiError.svelte';
	import Select from './Select.svelte';
	import ZoneName from './ZoneName.svelte';

	let {
		filters,
		facets,
		editing = $bindable(false)
	}: { filters: Filters; facets: Section<Facets>; editing?: boolean } = $props();

	const RANGE_KEYS = ['range', 'from', 'to'];

	let open = $state(false);
	let customOpen = $state(false);
	let rangeError = $state('');
	// Seeded from the URL on navigation only: a refresh replaces `filters` and must not reset edits.
	let fields = $state(seed(false));

	$effect(() => {
		editing = open || customOpen;
	});

	const path = $derived(page.url.pathname);
	const params = $derived([...toSearchParams(filters)]);
	const rangeParams = $derived(params.filter(([k]) => RANGE_KEYS.includes(k)));
	const otherParams = $derived(params.filter(([k]) => !RANGE_KEYS.includes(k)));
	const count = $derived(activeFilterCount(filters));
	const clearHref = $derived(`${path}?${new URLSearchParams(rangeParams)}`);

	const options = (values: readonly string[], text: (v: string) => string = (v) => v) =>
		values.map((value) => ({ value, label: text(value) }));
	const channelOptions = options(CHANNELS, (v) => CHANNEL_LABELS[v as keyof typeof CHANNEL_LABELS]);
	const stateOptions = options(STATES);

	afterNavigate(() => {
		open = false;
		customOpen = false;
		fields = seed(true);
	});

	function seed(local: boolean) {
		const f = filters;
		const input = (d: Date) =>
			f.range !== 'custom'
				? ''
				: local
					? new Date(d.getTime() - d.getTimezoneOffset() * 60_000).toISOString().slice(0, 16)
					: d.toISOString().slice(0, 16);
		return {
			channel: f.channel ?? '',
			app: f.app ?? '',
			state: f.state ?? '',
			errorType: f.errorType ?? '',
			sender: f.sender ?? '',
			recipient: f.recipient ?? '',
			from: input(f.from),
			to: input(f.to)
		};
	}

	function navigate(entries: [string, string][]) {
		const query = toSearchParams(parseFilters(new URLSearchParams(entries), new Date()));
		goto(`${path}?${query}`);
	}

	function applyFilters(event: SubmitEvent) {
		event.preventDefault();
		const entries: [string, string][] = [];
		for (const [k, v] of new FormData(event.currentTarget as HTMLFormElement)) {
			if (typeof v === 'string' && v.trim() !== '') entries.push([k, v.trim()]);
		}
		navigate(entries);
	}

	// With JavaScript the inputs are local times; without it the server reads them as UTC.
	function applyCustom(event: SubmitEvent) {
		event.preventDefault();
		const from = new Date(fields.from);
		const to = new Date(fields.to);
		if (Number.isNaN(from.getTime()) || Number.isNaN(to.getTime()) || from >= to) {
			rangeError = 'From must be before To.';
			return;
		}
		rangeError = '';
		navigate([...otherParams, ['from', from.toISOString()], ['to', to.toISOString()]]);
	}
</script>

{#snippet hidden(entries: [string, string][])}
	{#each entries as [name, value] (name)}
		<input type="hidden" {name} {value} />
	{/each}
{/snippet}

<div class="flex flex-col gap-2">
	<Collapsible.Root bind:open>
		<Collapsible.Trigger>Filters{count > 0 ? ` · ${count}` : ''}</Collapsible.Trigger>
		<Collapsible.Content>
			<form
				method="GET"
				action={path}
				onsubmit={applyFilters}
				class="flex flex-col gap-3.5"
				data-testid="filters"
			>
				{@render hidden(rangeParams)}
				<Field label="Message type">
					{#snippet children(control)}
						<Select
							{...control}
							name="channel"
							anyLabel="Any"
							options={channelOptions}
							bind:value={fields.channel}
						/>
					{/snippet}
				</Field>
				{#if !facets.ok}
					<ApiError reason={facets.reason} />
				{/if}
				<Field label="Subscriber app">
					{#snippet children(control)}
						{#if facets.ok}
							<Select
								{...control}
								name="app"
								anyLabel="Any"
								options={options(facets.data.apps)}
								bind:value={fields.app}
							/>
						{:else}
							<Input {...control} name="app" bind:value={fields.app} />
						{/if}
					{/snippet}
				</Field>
				<Field label="State">
					{#snippet children(control)}
						<Select
							{...control}
							name="state"
							anyLabel="Any"
							options={stateOptions}
							bind:value={fields.state}
						/>
					{/snippet}
				</Field>
				<Field label="Error type">
					{#snippet children(control)}
						{#if facets.ok}
							<Select
								{...control}
								name="error_type"
								anyLabel="Any"
								options={options(facets.data.errorTypes)}
								bind:value={fields.errorType}
							/>
						{:else}
							<Input {...control} name="error_type" bind:value={fields.errorType} />
						{/if}
					{/snippet}
				</Field>
				<Field label="Sender">
					{#snippet children(control)}
						<Input {...control} name="sender" autocomplete="off" bind:value={fields.sender} />
					{/snippet}
				</Field>
				<Field label="Recipient">
					{#snippet children(control)}
						<Input {...control} name="recipient" autocomplete="off" bind:value={fields.recipient} />
					{/snippet}
				</Field>
				<div class="grid grid-cols-[repeat(auto-fit,minmax(9.375rem,1fr))] gap-2">
					<Button type="submit">Apply</Button>
					<Button variant="outline" href={clearHref}>Clear</Button>
				</div>
			</form>
		</Collapsible.Content>
	</Collapsible.Root>

	<Collapsible.Root bind:open={customOpen}>
		<Collapsible.Trigger>Custom range</Collapsible.Trigger>
		<Collapsible.Content>
			<form
				method="GET"
				action={path}
				onsubmit={applyCustom}
				class="flex flex-col gap-3.5"
				data-testid="custom-range"
				novalidate
			>
				{@render hidden(otherParams)}
				<Field label="From">
					{#snippet children(control)}
						<Input {...control} name="from" type="datetime-local" bind:value={fields.from} />
					{/snippet}
				</Field>
				<Field label="To">
					{#snippet children(control)}
						<Input {...control} name="to" type="datetime-local" bind:value={fields.to} />
					{/snippet}
				</Field>
				<p class="text-(length:--font-size-meta) text-muted-foreground">Times in <ZoneName /></p>
				{#if rangeError}
					<p
						role="alert"
						class="text-(length:--font-size-meta) font-(--control-weight) text-destructive"
					>
						{rangeError}
					</p>
				{/if}
				<Button type="submit">Show range</Button>
			</form>
		</Collapsible.Content>
	</Collapsible.Root>
</div>
