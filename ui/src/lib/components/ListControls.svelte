<script lang="ts">
	import { page } from '$app/state';
	import { activeFilters, toSearchParams, type Filters } from '../filters.js';
	import type { Facets, Section } from '../types.js';
	import ActiveFilters from './ActiveFilters.svelte';
	import FilterForm from './FilterForm.svelte';
	import RangeChips from './RangeChips.svelte';
	import StateChips from './StateChips.svelte';

	// The top of the overview and of the list. The order is the order of the Tab key: nothing is moved with CSS.
	let {
		filters,
		facets,
		stateRow = false,
		editing = $bindable(false)
	}: {
		filters: Filters;
		facets: Section<Facets>;
		/** The state has a row of its own: it is no field of the form and no active filter. */
		stateRow?: boolean;
		editing?: boolean;
	} = $props();

	const active = $derived(activeFilters(stateRow ? { ...filters, state: undefined } : filters));
	const clearHref = $derived.by(() => {
		const { range, from, to } = filters;
		const state = stateRow ? filters.state : undefined;
		return `${page.url.pathname}?${toSearchParams({ range, from, to, state })}`;
	});
</script>

<div class="flex flex-col gap-2">
	<!-- Two columns, or one where large text leaves no room for two. -->
	<div
		class="grid grid-cols-[repeat(auto-fit,minmax(max(8.5rem,40%),1fr))] gap-2 xl:flex xl:flex-wrap xl:items-center"
	>
		<div class="col-span-full min-w-0"><RangeChips {filters} /></div>
		<FilterForm {filters} {facets} {stateRow} {clearHref} count={active.length} bind:editing />
	</div>
	{#if stateRow}<StateChips {filters} />{/if}
	{#if active.length > 0}<ActiveFilters {filters} {active} {clearHref} />{/if}
</div>
