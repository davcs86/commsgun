<script lang="ts">
	import CheckIcon from '@lucide/svelte/icons/check';
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import { onMount, type Snippet } from 'svelte';
	import { afterNavigate, goto } from '$app/navigation';
	import { page } from '$app/state';
	import {
		Button,
		Collapsible,
		Field,
		FormActions,
		Input,
		NativeSelect,
		Sheet
	} from '@hom3lab/tenant-kit-ui';
	import {
		CHANNELS,
		STATES,
		parseFilters,
		rangeTooLong,
		toSearchParams,
		type Filters
	} from '../filters.js';
	import { channelLabel, errorLabel, stateLabel, type Facets, type Section } from '../types.js';
	import ZoneName from './ZoneName.svelte';

	// Filters and Custom range, two cells of the grid in ListControls: buttons that open a sheet, and without JavaScript
	// a details each.
	let {
		filters,
		facets,
		stateRow,
		count,
		clearHref,
		editing = $bindable(false)
	}: {
		filters: Filters;
		facets: Section<Facets>;
		stateRow: boolean;
		count: number;
		clearHref: string;
		editing?: boolean;
	} = $props();

	const RANGE_KEYS = ['range', 'from', 'to'];
	const NO_TIME = 'Enter a date and time';

	const id = $props.id();
	// A form opened before the script ran goes on in its sheet, with what its controls hold.
	const typed = { filters: opened('filters'), range: opened('range') };
	let open = $state(typed.filters !== null);
	let customOpen = $state(typed.range !== null);
	let hydrated = $state(false);
	onMount(() => {
		hydrated = true;
	});

	let errors = $state<{ from?: string; to?: string }>({});
	let fromInput = $state<HTMLInputElement | null>(null);
	let toInput = $state<HTMLInputElement | null>(null);
	// Seeded from the URL on navigation only: a refresh replaces `filters` and must not reset edits.
	let fields = $state({ ...seed(false), ...typed.filters, ...typed.range });

	$effect(() => {
		editing = open || customOpen;
	});

	const path = $derived(page.url.pathname);
	const params = $derived([...toSearchParams(filters)]);
	const rangeParams = $derived(params.filter(([k]) => RANGE_KEYS.includes(k)));
	const otherParams = $derived(params.filter(([k]) => !RANGE_KEYS.includes(k)));
	const stateParam = $derived(params.filter(([k]) => stateRow && k === 'state'));
	const custom = $derived(filters.range === 'custom');

	afterNavigate(({ type }) => {
		errors = {};
		fields = seed(true);
		if (type !== 'enter') {
			open = customOpen = false;
			return;
		}
		Object.assign(fields, typed.filters);
		if (!typed.range) return;
		// The form said UTC until now.
		const local = (utc: string) => utc && inputTime(new Date(`${utc}Z`), true);
		fields.from = local(typed.range.from);
		fields.to = local(typed.range.to);
	});

	/** The values of the form's controls, by name, or null when it is not open or not on the page. */
	function opened(form: string): Record<string, string> | null {
		if (typeof document === 'undefined') return null;
		const details = document.getElementById(`${id}-${form}`) as HTMLDetailsElement | null;
		if (!details?.open) return null;
		const controls = details.querySelectorAll<HTMLInputElement | HTMLSelectElement>(
			'input:not([type="hidden"]), select'
		);
		return Object.fromEntries([...controls].map((c) => [c.name, c.value]));
	}

	/** d as a datetime-local input holds it: in the browser's zone, or in UTC. */
	function inputTime(d: Date, local: boolean): string {
		const offset = local ? d.getTimezoneOffset() * 60_000 : 0;
		return new Date(d.getTime() - offset).toISOString().slice(0, 16);
	}

	/** The filters by the names of their controls. */
	function seed(local: boolean) {
		const f = filters;
		const input = (d: Date) => (f.range === 'custom' ? inputTime(d, local) : '');
		return {
			channel: f.channel ?? '',
			app: f.app ?? '',
			state: f.state ?? '',
			error_type: f.errorType ?? '',
			sender: f.sender ?? '',
			recipient: f.recipient ?? '',
			from: input(f.from),
			to: input(f.to)
		};
	}

	/** The API lists only what a message has; a select without the address's value would drop it on Apply. */
	const withChosen = (values: string[], chosen: string | undefined) =>
		chosen === undefined || values.includes(chosen) ? values : [...values, chosen];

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

	function refused(from: Date, to: Date): typeof errors {
		const missing = (d: Date) => (Number.isNaN(d.getTime()) ? NO_TIME : undefined);
		if (missing(from) || missing(to)) return { from: missing(from), to: missing(to) };
		if (from >= to) return { to: 'From must be before To.' };
		if (rangeTooLong(from, to))
			return { from: 'Choose 30 days or less. Messages are kept for 30 days.' };
		return {};
	}

	// With JavaScript the inputs are local times; without it the server reads them as UTC.
	function applyCustom(event: SubmitEvent) {
		event.preventDefault();
		const from = new Date(fields.from);
		const to = new Date(fields.to);
		errors = refused(from, to);
		if (errors.from || errors.to) {
			(errors.from ? fromInput : toInput)?.focus();
			return;
		}
		navigate([...otherParams, ['from', from.toISOString()], ['to', to.toISOString()]]);
	}
</script>

{#snippet hidden(entries: [string, string][])}
	{#each entries as [name, value] (name)}
		<input type="hidden" {name} {value} />
	{/each}
{/snippet}

{#snippet choices(values: readonly string[], text = (v: string) => v)}
	<option value="">Any</option>
	{#each values as value (value)}<option {value}>{text(value)}</option>{/each}
{/snippet}

{#snippet filtersForm()}
	<form
		method="GET"
		action={path}
		onsubmit={applyFilters}
		class="flex flex-col gap-3.5"
		data-testid="filters"
	>
		{@render hidden([...rangeParams, ...stateParam])}
		<Field label="Message type">
			{#snippet children(control)}
				<NativeSelect {...control} name="channel" bind:value={fields.channel}>
					{@render choices(CHANNELS, channelLabel)}
				</NativeSelect>
			{/snippet}
		</Field>
		<Field
			label="Subscriber app"
			hint={facets.ok ? undefined : 'The list of apps couldn’t be loaded. Type the name.'}
		>
			{#snippet children(control)}
				{#if facets.ok}
					<NativeSelect {...control} name="app" bind:value={fields.app}>
						{@render choices(withChosen(facets.data.apps, filters.app))}
					</NativeSelect>
				{:else}
					<Input {...control} name="app" bind:value={fields.app} />
				{/if}
			{/snippet}
		</Field>
		{#if !stateRow}
			<Field label="State">
				{#snippet children(control)}
					<NativeSelect {...control} name="state" bind:value={fields.state}>
						{@render choices(STATES, stateLabel)}
					</NativeSelect>
				{/snippet}
			</Field>
		{/if}
		<Field
			label="Error type"
			hint={facets.ok
				? undefined
				: 'The list of error types couldn’t be loaded. Type the code, such as timeout.'}
		>
			{#snippet children(control)}
				{#if facets.ok}
					<NativeSelect {...control} name="error_type" bind:value={fields.error_type}>
						{@render choices(withChosen(facets.data.errorTypes, filters.errorType), errorLabel)}
					</NativeSelect>
				{:else}
					<Input {...control} name="error_type" bind:value={fields.error_type} />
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
		<FormActions>
			<Button type="submit">Apply</Button>
			<Button variant="outline" href={clearHref}>Clear</Button>
		</FormActions>
	</form>
{/snippet}

{#snippet rangeForm()}
	<form
		method="GET"
		action={path}
		onsubmit={applyCustom}
		class="flex flex-col gap-3.5"
		data-testid="custom-range"
		novalidate
	>
		{@render hidden(otherParams)}
		<Field label="From" error={errors.from}>
			{#snippet children(control)}
				<Input
					{...control}
					name="from"
					type="datetime-local"
					bind:value={fields.from}
					bind:ref={fromInput}
				/>
			{/snippet}
		</Field>
		<Field label="To" error={errors.to}>
			{#snippet children(control)}
				<Input
					{...control}
					name="to"
					type="datetime-local"
					bind:value={fields.to}
					bind:ref={toInput}
				/>
			{/snippet}
		</Field>
		<p class="text-(length:--font-size-meta) text-muted-foreground">Times in <ZoneName /></p>
		<Button type="submit">Show range</Button>
	</form>
{/snippet}

{#snippet trigger(text: string, pressed: boolean, isOpen: boolean, show: () => void)}
	<Button
		variant="outline"
		aria-haspopup="dialog"
		aria-expanded={isOpen}
		aria-current={pressed ? 'true' : undefined}
		onclick={show}
		class={[
			'min-w-0 shrink justify-between px-3.5 text-left whitespace-normal',
			pressed && 'border-primary bg-accent text-accent-foreground'
		]}
	>
		{text}
		{#if pressed}<CheckIcon aria-hidden="true" />{:else}<ChevronDownIcon aria-hidden="true" />{/if}
	</Button>
{/snippet}

{#snippet disclosure(form: string, text: string, pressed: boolean, content: Snippet)}
	<Collapsible.Root
		id="{id}-{form}"
		class={[
			'min-w-0 open:col-span-full xl:open:basis-full',
			pressed && 'border-primary not-open:bg-accent'
		]}
	>
		<Collapsible.Trigger class={['min-h-11.5', pressed && '[&>svg]:hidden']}>
			<span class="flex items-center justify-between gap-2">
				{text}
				{#if pressed}<CheckIcon aria-hidden="true" class="size-4 shrink-0" />{/if}
			</span>
		</Collapsible.Trigger>
		<Collapsible.Content class="max-w-112">{@render content()}</Collapsible.Content>
	</Collapsible.Root>
{/snippet}

{#snippet sheet(title: string, description: string, content: Snippet)}
	<Sheet.Content>
		<Sheet.Header>
			<Sheet.Title>{title}</Sheet.Title>
			<Sheet.Description>{description}</Sheet.Description>
		</Sheet.Header>
		{@render content()}
	</Sheet.Content>
{/snippet}

{#if hydrated}
	{@render trigger(
		`Filters${count > 0 ? ` · ${count}` : ''}`,
		false,
		open,
		() => (open = true)
	)}
	{@render trigger('Custom range', custom, customOpen, () => (customOpen = true))}
	<Sheet.Root bind:open>
		{@render sheet('Filters', 'Choose filters, then press Apply.', filtersForm)}
	</Sheet.Root>
	<Sheet.Root bind:open={customOpen}>
		{@render sheet(
			'Custom range',
			'Choose a start and an end, then press Show range.',
			rangeForm
		)}
	</Sheet.Root>
{:else}
	{@render disclosure('filters', `Filters${count > 0 ? ` · ${count}` : ''}`, false, filtersForm)}
	{@render disclosure('range', 'Custom range', custom, rangeForm)}
{/if}
