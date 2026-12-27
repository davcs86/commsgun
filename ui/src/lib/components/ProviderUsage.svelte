<script lang="ts">
	import { Card, Progress } from '@hom3lab/tenant-kit-ui';
	import { channelLabel, type ProviderStatus, type WindowUsage } from '../types.js';
	import LocalTime from './LocalTime.svelte';

	let { providers }: { providers: ProviderStatus[] } = $props();
	const id = $props.id();

	const PAUSE_REASONS: Record<string, string> = {
		daily_quota: 'Daily quota reached',
		monthly_quota: 'Monthly quota reached',
		rate_limit: 'Rate limited',
		auth: 'Provider rejected the API key',
		account: 'Provider rejected the account or its domain',
		credential: 'Its stored key can’t be read',
		window_minute: 'Minute limit reached',
		window_day: 'Daily limit reached',
		window_month: 'Monthly limit reached'
	};
	// Only a limit of days or months ends at its time; after any other pause the API tries, and may pause again.
	const RESUMES = ['daily_quota', 'window_day', 'window_month'];
</script>

{#snippet usage(w: WindowUsage, span: string, name: string)}
	{#if w.limit > 0}
		<p class="tabular-nums">{w.used} / {w.limit} {span}</p>
		<Progress aria-label={name} value={Math.min(w.used, w.limit)} max={w.limit} />
		{#if w.resetsAt}
			<p class="text-muted-foreground">resets <LocalTime iso={w.resetsAt} /></p>
		{/if}
	{:else}
		<p class="tabular-nums">{w.used} {span}</p>
	{/if}
{/snippet}

<Card.Root role="region" aria-labelledby={id}>
	<Card.Header>
		<Card.Title {id}>Provider usage</Card.Title>
	</Card.Header>
	<Card.Content>
		<ul class="flex flex-col">
			{#each providers as p (`${p.channel}/${p.id}`)}
				<li class="flex flex-col gap-1 border-b py-3 first:pt-0 last:border-b-0 last:pb-0">
					<div class="flex flex-wrap items-baseline justify-between gap-x-3">
						<span class="font-(--control-weight)">{channelLabel(p.channel)}</span>
						{#if p.name === null}
							<span>No provider · {p.held} held</span>
						{:else}
							<span class="min-w-0 wrap-anywhere">{p.label}</span>
						{/if}
					</div>
					{#if p.name !== null}
						{@render usage(p.day, 'today', `${p.label} daily usage`)}
						{@render usage(p.month, 'this month', `${p.label} monthly usage`)}
						<p class="text-(length:--font-size-meta) text-muted-foreground tabular-nums">
							{p.minute.used} / {p.minute.limit} this minute
						</p>
						{#if !p.enabled}
							<p class="font-(--control-weight)">Disabled</p>
						{:else if p.pauseReason}
							<p class="font-(--control-weight)">
								<span>{PAUSE_REASONS[p.pauseReason] ?? p.pauseReason}</span>
								{#if p.pausedUntil}
									· <span>
										{RESUMES.includes(p.pauseReason) ? 'resumes' : 'tries again'}
										<LocalTime iso={p.pausedUntil} />
									</span>
								{/if}
							</p>
						{/if}
					{/if}
				</li>
			{/each}
		</ul>
	</Card.Content>
</Card.Root>
