<script lang="ts">
	import { onMount } from 'svelte';
	import { goto, invalidateAll, preloadData } from '$app/navigation';
	import { page } from '$app/state';
	import { Alert, Button, FormSheet, PageHeader } from '@hom3lab/tenant-kit-ui';
	import ApiError from '../../lib/components/ApiError.svelte';
	import Breakdown from '../../lib/components/Breakdown.svelte';
	import FilterForm from '../../lib/components/FilterForm.svelte';
	import OutcomeChart from '../../lib/components/OutcomeChart.svelte';
	import ProviderUsage from '../../lib/components/ProviderUsage.svelte';
	import RangeChips from '../../lib/components/RangeChips.svelte';
	import StatTiles from '../../lib/components/StatTiles.svelte';
	import { REFRESH_INTERVAL_MS } from '../../lib/constants.js';
	import { toSearchParams } from '../../lib/filters.js';
	import ProbePage from './probe/+page.svelte';
	import { openProbe, PROBE_TITLE, type ProbeSheet } from './probe/sheet.js';

	let { data } = $props();

	const here = $derived(page.url.pathname + page.url.search);
	const messagesHref = $derived(`/messages?${toSearchParams(data.filters)}`);
	const forbidden = $derived(!data.stats.ok && data.stats.reason === 'forbidden');
	const sheet = $derived(openProbe());
	let editing = $state(false);
	let refreshing = false;

	onMount(() => {
		const timer = setInterval(() => {
			if (document.visibilityState !== 'visible' || editing || sheet || refreshing) return;
			refresh();
		}, REFRESH_INTERVAL_MS);
		return () => clearInterval(timer);
	});

	function refresh(e?: MouseEvent) {
		e?.preventDefault();
		refreshing = true;
		invalidateAll().finally(() => (refreshing = false));
	}

	async function inSheet(e: MouseEvent) {
		if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey)
			return;
		const a = e.currentTarget as HTMLAnchorElement;
		e.preventDefault();
		const result = await preloadData(a.href);
		if (result.type !== 'loaded' || result.status !== 200) return goto(a.href);
		const probe: ProbeSheet = { data: result.data };
		await goto(a.href, { state: { probe } as App.PageState, shallow: true });
	}
</script>

<svelte:head><title>Overview</title></svelte:head>

<PageHeader title="Overview" description="Signed in as {data.user.username}">
	{#snippet actions()}
		{#if !forbidden}
			<Button variant="outline" href={here} onclick={refresh}>Refresh</Button>
		{/if}
		{#if data.canProbe}
			<Button href="/probe" data-drawer={PROBE_TITLE} onclick={inSheet}>Send probe</Button>
		{/if}
	{/snippet}
</PageHeader>

{#if forbidden}
	<Alert.Root class="max-w-180">
		<Alert.Description>Your roles do not include reading messages.</Alert.Description>
	</Alert.Root>
{:else}
	<div
		class="grid max-w-180 grid-cols-1 gap-4.5 xl:mx-auto xl:w-230 xl:max-w-none xl:grid-cols-2 xl:gap-x-6"
	>
		<div class="contents xl:flex xl:min-w-0 xl:flex-col xl:gap-4.5">
			<div class="flex flex-col gap-2">
				<RangeChips filters={data.filters} />
				<FilterForm filters={data.filters} facets={data.facets} bind:editing />
			</div>
			{#if data.stats.ok}
				<StatTiles totals={data.stats.data.totals} />
				<OutcomeChart stats={data.stats.data} />
			{:else}
				<ApiError reason={data.stats.reason} retryHref={here} />
			{/if}
			<Button variant="ghost" href={messagesHref} class="self-start">View messages</Button>
		</div>
		<div class="contents xl:flex xl:min-w-0 xl:flex-col xl:gap-4.5">
			{#if data.overview.ok}
				<ProviderUsage providers={data.overview.data.providers} />
			{:else}
				<ApiError reason={data.overview.reason} retryHref={here} />
			{/if}
			{#if data.stats.ok}
				<Breakdown title="Errors by type" rows={data.stats.data.byErrorType} />
				<Breakdown title="By app" rows={data.stats.data.byApp} />
			{/if}
		</div>
	</div>
{/if}

{#if sheet}
	<FormSheet title={PROBE_TITLE} open onClose={() => history.back()}>
		<ProbePage data={sheet.data as never} form={page.form as never} />
	</FormSheet>
{/if}
