<script lang="ts">
	import type { Outcome } from '../outcomes.js';

	// The square of the chart's legend. Only the five outcomes have a colour; space keeps its place for the others.
	let { state, space = false }: { state: string; space?: boolean } = $props();

	const SWATCH: Record<Outcome, string> = {
		delivered: 'bg-(--outcome-delivered)',
		complained: 'bg-(--outcome-complained)',
		bounced: 'bg-(--outcome-bounced)',
		failed: 'bg-(--outcome-failed)',
		expired: 'bg-(--outcome-expired)'
	};
	const colour = $derived(Object.hasOwn(SWATCH, state) ? SWATCH[state as Outcome] : undefined);
</script>

{#if colour || space}
	<span aria-hidden="true" class={['size-2.5 shrink-0 rounded-xs', colour]}></span>
{/if}
