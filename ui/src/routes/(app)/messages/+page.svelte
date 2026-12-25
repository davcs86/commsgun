<script lang="ts">
	import { page } from '$app/state';
	import { Button, EmptyState, Page, PageHeader } from '@hom3lab/tenant-kit-ui';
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
	import { inSentence } from '../../../lib/time.js';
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
			? `from ${inSentence(rangeText(data.filters, data.now, zone.current))}`
			: `in the last ${QUICK_RANGE_TEXT[data.filters.range]}`
	);
	const filtered = $derived(activeFilters(data.filters).length > 0);
	const { range, from, to } = $derived(data.filters);
</script>

<svelte:head><title>Messages · {appName}</title></svelte:head>

<!-- One column at every width: the controls and the table take the whole 920 px block (spec 7.3). -->
<Page.Root>
	<PageHeader title="Messages" description={forbidden ? undefined : `Created ${created}`} />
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
	{:else if data.messages.data.items.length > 0}
		<MessageList
			items={data.messages.data.items}
			now={data.now}
			list={listQuery(page.url.searchParams)}
		/>
		{#if paged || olderHref}
			<nav aria-label="Pages" class="flex flex-wrap gap-2">
				{#if paged}
					<Button variant="outline" href={newestHref}>Newest</Button>
				{/if}
				{#if olderHref}
					<Button variant="outline" href={olderHref}>Older</Button>
				{/if}
			</nav>
		{/if}
	{:else if paged}
		<EmptyState title="No more messages here">
			<Button variant="outline" href={newestHref}>Newest</Button>
		</EmptyState>
	{:else if filtered}
		<EmptyState title="No messages match these filters">
			<Button variant="outline" href="/messages?{toSearchParams({ range, from, to })}">
				Clear filters
			</Button>
		</EmptyState>
	{:else}
		<EmptyState title="No messages in this range">
			{#if range !== '30d'}
				<Button variant="outline" href="/messages?range=30d">Show the last 30 days</Button>
			{/if}
		</EmptyState>
	{/if}
</Page.Root>
