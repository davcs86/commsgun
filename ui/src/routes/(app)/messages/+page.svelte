<script lang="ts">
	import { page } from '$app/state';
	import { Button, PageHeader } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../lib/app.js';
	import ApiError from '../../../lib/components/ApiError.svelte';
	import ListControls from '../../../lib/components/ListControls.svelte';
	import MessageList from '../../../lib/components/MessageList.svelte';
	import {
		QUICK_RANGE_TEXT,
		activeFilters,
		listQuery,
		rangeText,
		toSearchParams
	} from '../../../lib/filters.js';
	import { pageZone } from '../../../lib/zone.svelte.js';

	let { data } = $props();

	const zone = pageZone();
	const here = $derived(page.url.pathname + page.url.search);
	const newestHref = $derived(`/messages?${toSearchParams(data.filters)}`);
	const olderHref = $derived.by(() => {
		if (!data.messages.ok || !data.messages.data.nextCursor) return undefined;
		const q = toSearchParams(data.filters);
		q.set('cursor', data.messages.data.nextCursor);
		return `/messages?${q}`;
	});
	const paged = $derived(page.url.searchParams.has('cursor'));
	const forbidden = $derived(!data.messages.ok && data.messages.reason === 'forbidden');
	const created = $derived(
		data.filters.range === 'custom'
			? `from ${rangeText(data.filters, data.now, zone.current)}`
			: `in the last ${QUICK_RANGE_TEXT[data.filters.range]}`
	);
	const filtered = $derived(activeFilters(data.filters).length > 0);
	const { range, from, to } = $derived(data.filters);
</script>

<svelte:head><title>Messages · {appName}</title></svelte:head>

<!-- One column at every width: the controls and the table take the whole 920 px block (spec 7.3). -->
<div class="flex max-w-180 flex-col gap-4.5 xl:mx-auto xl:w-230 xl:max-w-none">
	<div class="flex flex-col gap-1">
		<PageHeader title="Messages" class="pb-0" />
		{#if !forbidden}
			<p class="text-(length:--font-size-secondary) text-muted-foreground" data-testid="shows">
				Created {created}
			</p>
		{/if}
	</div>
	{#if !forbidden}
		<ListControls filters={data.filters} facets={data.facets} stateRow />
	{/if}
	{#if !data.messages.ok}
		<ApiError
			reason={data.messages.reason}
			what="the messages"
			retryHref={here}
			newestHref={paged ? newestHref : undefined}
		/>
	{:else}
		{#if data.messages.data.items.length > 0}
			<MessageList
				items={data.messages.data.items}
				now={data.now}
				list={listQuery(page.url.searchParams)}
			/>
		{:else}
			<div
				class="flex flex-col items-center gap-3 rounded-(--radius-card-summary) border border-dashed p-5.5 text-center text-muted-foreground"
			>
				{#if paged}
					<p>No more messages here</p>
					<Button variant="outline" href={newestHref}>Newest</Button>
				{:else if filtered}
					<p>No messages match these filters</p>
					<Button variant="outline" href="/messages?{toSearchParams({ range, from, to })}">
						Clear filters
					</Button>
				{:else}
					<p>No messages in this range</p>
					{#if range !== '30d'}
						<Button variant="outline" href="/messages?range=30d">Show the last 30 days</Button>
					{/if}
				{/if}
			</div>
		{/if}
		{#if data.messages.data.items.length > 0 && (paged || olderHref)}
			<nav aria-label="Pages" class="flex flex-wrap gap-2">
				{#if paged}
					<Button variant="outline" href={newestHref}>Newest</Button>
				{/if}
				{#if olderHref}
					<Button variant="outline" href={olderHref}>Older</Button>
				{/if}
			</nav>
		{/if}
	{/if}
</div>
