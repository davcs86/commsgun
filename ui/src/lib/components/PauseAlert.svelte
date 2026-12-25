<script lang="ts">
	import { Alert } from '@hom3lab/tenant-kit-ui';
	import { atTime } from '../time.js';
	import { channelLabel, type ProviderStatus } from '../types.js';
	import LocalTime from './LocalTime.svelte';

	let { providers }: { providers: ProviderStatus[] } = $props();

	// Only a daily limit ends at a known time; the other reasons not listed here come and go with every refresh.
	const REASONS: Record<string, { text: string; next?: string }> = {
		daily_quota: { text: 'daily quota reached', next: 'Sending resumes' },
		window_day: { text: 'daily limit reached', next: 'Sending resumes' },
		monthly_quota: { text: 'monthly quota reached', next: 'commsgun tries again' },
		auth: { text: 'the provider refused the API key' }
	};
	const paused = $derived(
		providers.filter((p) => p.name !== null && Object.hasOwn(REASONS, p.pauseReason ?? ''))
	);
</script>

{#each paused as p (p.channel)}
	{@const reason = REASONS[p.pauseReason ?? '']}
	<Alert.Root variant="destructive" data-testid="paused">
		<Alert.Description>
			<strong>{channelLabel(p.channel)} is paused: {reason.text}.</strong>
			{#if !reason.next}
				Check the key.
			{:else if p.pausedUntil}
				{reason.next} <LocalTime iso={p.pausedUntil} format={atTime} />.
			{/if}
		</Alert.Description>
	</Alert.Root>
{/each}
