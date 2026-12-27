<script lang="ts">
	import { Alert } from '@hom3lab/tenant-kit-ui';
	import { atTime } from '../time.js';
	import { CHANNELS, channelLabel, type ProviderStatus } from '../types.js';
	import LocalTime from './LocalTime.svelte';

	let { providers }: { providers: ProviderStatus[] } = $props();

	// What ends by itself has `next`, what needs somebody has `check`; other reasons come and go with every refresh.
	const REASONS: Record<string, { text: string; next?: string; check?: string }> = {
		daily_quota: { text: 'daily quota reached', next: 'Sending resumes' },
		window_day: { text: 'daily limit reached', next: 'Sending resumes' },
		window_month: { text: 'monthly limit reached', next: 'Sending resumes' },
		monthly_quota: { text: 'monthly quota reached', next: 'commsgun tries again' },
		auth: { text: 'the provider refused the API key', check: 'Check the key.' },
		account: {
			text: 'the provider refused the account or its domain',
			check: 'Check both at the provider.'
		},
		credential: { text: 'its stored key can’t be read', check: 'Enter the key again.' }
	};
	const reasonOf = (p: ProviderStatus) =>
		Object.hasOwn(REASONS, p.pauseReason ?? '') ? REASONS[p.pauseReason ?? ''] : undefined;

	const channels = $derived(
		CHANNELS.map((channel) => {
			const enabled = providers.filter((p) => p.channel === channel && p.name !== null && p.enabled);
			const paused = enabled.filter(reasonOf);
			const stopped = paused.length === enabled.length;
			return {
				channel,
				several: enabled.length > 1,
				stopped,
				// While another one sends, a limit that was reached is no event.
				told: stopped ? paused : paused.filter((p) => reasonOf(p)?.check)
			};
		}).filter((c) => c.told.length > 0)
	);
</script>

{#snippet then(p: ProviderStatus)}
	{@const reason = reasonOf(p)}
	{#if reason?.check}
		{reason.check}
	{:else if reason?.next && p.pausedUntil}
		{reason.next} <LocalTime iso={p.pausedUntil} format={atTime} />.
	{/if}
{/snippet}

{#each channels as c (c.channel)}
	{#if c.several && c.stopped}
		<Alert.Root variant="destructive" data-testid="paused">
			<Alert.Description>
				<strong>{channelLabel(c.channel)} is paused: no provider can send.</strong>
				<ul>
					{#each c.told as p (p.id)}
						<li class="wrap-anywhere">{p.label}: {reasonOf(p)?.text}. {@render then(p)}</li>
					{/each}
				</ul>
			</Alert.Description>
		</Alert.Root>
	{:else}
		{#each c.told as p (p.id)}
			<Alert.Root variant="destructive" data-testid="paused">
				<Alert.Description class="wrap-anywhere">
					<strong>
						{c.several ? p.label : channelLabel(c.channel)} is paused: {reasonOf(p)?.text}.
					</strong>
					{@render then(p)}
				</Alert.Description>
			</Alert.Root>
		{/each}
	{/if}
{/each}
