<script lang="ts">
	import type { HTMLSelectAttributes } from 'svelte/elements';

	// The design system's native select (COMPONENTS §2): the Input's box, the native arrow hidden for a 16 px chevron.
	// The kit ships none, so it is drawn here from the tokens.
	let {
		value = $bindable(),
		options,
		anyLabel,
		...restProps
	}: Omit<HTMLSelectAttributes, 'value'> & {
		value?: string;
		/** Each option's value and its text. */
		options: readonly { value: string; label: string }[];
		/** The empty choice's text: no filter. */
		anyLabel?: string;
	} = $props();
</script>

<div class="relative">
	<select
		bind:value
		class="h-(--control-height) w-full min-w-0 appearance-none rounded-(--radius-input) border border-input bg-background pr-9 pl-3 text-(length:--font-size-input) leading-[1.4] text-foreground shadow-xs focus-visible:border-primary focus-visible:ring-3 focus-visible:ring-primary/32 focus-visible:outline-none aria-invalid:border-destructive"
		{...restProps}
	>
		{#if anyLabel !== undefined}<option value="">{anyLabel}</option>{/if}
		{#each options as option (option.value)}
			<option value={option.value}>{option.label}</option>
		{/each}
	</select>
	<svg
		aria-hidden="true"
		viewBox="0 0 24 24"
		class="pointer-events-none absolute top-1/2 right-3 size-4 -translate-y-1/2 fill-none stroke-current stroke-2"
		stroke-linecap="round"
		stroke-linejoin="round"
	>
		<path d="m6 9 6 6 6-6" />
	</svg>
</div>
