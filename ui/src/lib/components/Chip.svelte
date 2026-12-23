<script lang="ts">
	import CheckIcon from '@lucide/svelte/icons/check';
	import { cn, toggleVariants } from '@hom3lab/tenant-kit-ui';
	import type { Snippet } from 'svelte';

	// A choice that must work without JavaScript is a link, the current one marked (COMPONENTS §7).
	let { href, current = false, children }: { href: string; current?: boolean; children: Snippet } =
		$props();
</script>

<a
	{href}
	aria-current={current ? 'page' : undefined}
	class={cn(
		toggleVariants({ pressed: current }),
		'min-w-(--target-min) max-w-full py-1 wrap-anywhere whitespace-normal hover:bg-accent'
	)}
>
	{#if current}<CheckIcon aria-hidden="true" class="size-3.5" />{/if}
	{@render children()}
</a>
