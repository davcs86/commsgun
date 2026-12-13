<script lang="ts">
	import { page } from '$app/state';
	import { RANGES, toSearchParams, type Filters, type RangeKey } from '../filters.js';

	let { filters }: { filters: Filters } = $props();

	// A single choice that must work without JavaScript: links, the current one marked (COMPONENTS §7).
	const href = (range: RangeKey) => `${page.url.pathname}?${toSearchParams({ ...filters, range })}`;
</script>

<nav aria-label="Range">
	<ul class="flex flex-wrap gap-2">
		{#each RANGES as range (range)}
			{@const current = filters.range === range}
			<li>
				<a
					href={href(range)}
					aria-current={current ? 'page' : undefined}
					class="inline-flex min-h-(--target-min) min-w-(--target-min) items-center justify-center gap-1.5 rounded-(--radius-input) border bg-card px-3.5 text-(length:--font-size-secondary) font-medium text-card-foreground hover:bg-accent aria-[current=page]:border-primary aria-[current=page]:bg-accent aria-[current=page]:font-(--control-weight) aria-[current=page]:text-accent-foreground"
				>
					{#if current}
						<svg
							aria-hidden="true"
							viewBox="0 0 24 24"
							class="size-3.5 fill-none stroke-current stroke-2"
							stroke-linecap="round"
							stroke-linejoin="round"
						>
							<path d="M20 6 9 17l-5-5" />
						</svg>
					{/if}
					{range}
				</a>
			</li>
		{/each}
	</ul>
</nav>
