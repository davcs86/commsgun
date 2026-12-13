<script lang="ts">
	import { page } from '$app/state';
	import { Button, PageHeader } from '@hom3lab/tenant-kit-ui';
	import ApiError from '../../../lib/components/ApiError.svelte';
	import FilterForm from '../../../lib/components/FilterForm.svelte';
	import MessageList from '../../../lib/components/MessageList.svelte';
	import RangeChips from '../../../lib/components/RangeChips.svelte';
	import { toSearchParams } from '../../../lib/filters.js';

	let { data } = $props();

	const here = $derived(page.url.pathname + page.url.search);
	const newestHref = $derived(`/messages?${toSearchParams(data.filters)}`);
	const olderHref = $derived.by(() => {
		if (!data.messages.ok || !data.messages.data.nextCursor) return undefined;
		const q = toSearchParams(data.filters);
		q.set('cursor', data.messages.data.nextCursor);
		return `/messages?${q}`;
	});
	const paged = $derived(page.url.searchParams.has('cursor'));
</script>

<svelte:head><title>Messages</title></svelte:head>

<PageHeader title="Messages" />

<!-- From 1280 px the controls come first, left, and the list right (DESIGN §2.1). -->
<div
	class="grid max-w-180 grid-cols-1 gap-4.5 xl:mx-auto xl:w-230 xl:max-w-none xl:grid-cols-2 xl:gap-x-6"
>
	<div class="flex min-w-0 flex-col gap-2">
		<RangeChips filters={data.filters} />
		<FilterForm filters={data.filters} facets={data.facets} />
	</div>
	<div class="flex min-w-0 flex-col gap-4.5">
		{#if data.messages.ok}
			<MessageList items={data.messages.data.items} />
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
		{:else}
			<ApiError reason={data.messages.reason} retryHref={here} />
		{/if}
	</div>
</div>
