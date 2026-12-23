<script lang="ts" generics="T">
	import type { Snippet } from 'svelte';
	import { page } from '$app/state';

	// On a phone one row that scrolls sideways from edge to edge of the screen; from 768 px up it wraps.
	let {
		label,
		items,
		chip
	}: { label: string; items: readonly T[]; chip: Snippet<[T]> } = $props();

	let row = $state<HTMLUListElement | null>(null);

	// The row starts with its current chip in view, also after the address changed.
	$effect(() => {
		void page.url.href;
		const current = row?.querySelector<HTMLElement>('[aria-current]');
		if (!row || !current) return;
		const start = current.offsetLeft;
		const end = start + current.offsetWidth;
		if (start < row.scrollLeft || end > row.scrollLeft + row.clientWidth)
			row.scrollLeft = (start + end - row.clientWidth) / 2;
	});
</script>

<nav aria-label={label} class="min-w-0">
	<!-- The padding leaves room for a chip's focus ring, which the scrolling box would cut. -->
	<ul
		bind:this={row}
		class="relative -mx-4 -my-1 flex gap-2 overflow-x-auto px-4 py-1 [scrollbar-width:none] md:m-0 md:flex-wrap md:overflow-visible md:p-0"
	>
		{#each items as item, i (i)}
			<li class="max-w-full shrink-0">{@render chip(item)}</li>
		{/each}
	</ul>
</nav>
