<script lang="ts">
	import { Card, Progress } from '@hom3lab/tenant-kit-ui';
	import { channelLabel, type ProviderStatus } from '../types.js';
	import LocalTime from './LocalTime.svelte';

	let { providers }: { providers: ProviderStatus[] } = $props();
	const id = $props.id();

	const PAUSE_REASONS: Record<string, string> = {
		daily_quota: 'Daily quota reached',
		monthly_quota: 'Monthly quota reached',
		rate_limit: 'Rate limited',
		auth: 'Provider rejected the API key',
		window_minute: 'Minute limit reached',
		window_day: 'Daily limit reached'
	};
	// Only a daily limit ends at its time; after any other pause the API tries, and may pause again.
	const RESUMES = ['daily_quota', 'window_day'];
</script>

<Card.Root role="region" aria-labelledby={id}>
	<Card.Header>
		<Card.Title {id}>Provider usage</Card.Title>
	</Card.Header>
	<Card.Content>
		<ul class="flex flex-col">
			{#each providers as p (p.channel)}
				<li class="flex flex-col gap-1 border-b py-3 first:pt-0 last:border-b-0 last:pb-0">
					<div class="flex flex-wrap items-baseline justify-between gap-x-3">
						<span class="font-(--control-weight)">{channelLabel(p.channel)}</span>
						{#if p.name === null}
							<span>No provider · {p.held} held</span>
						{:else}
							<span class="min-w-0 wrap-anywhere">{p.name}</span>
						{/if}
					</div>
					{#if p.name !== null}
						{#if p.day.limit > 0}
							<p class="tabular-nums">{p.day.used} / {p.day.limit} today</p>
							<Progress
								aria-label="{p.name} daily usage"
								value={Math.min(p.day.used, p.day.limit)}
								max={p.day.limit}
							/>
						{:else}
							<p class="tabular-nums">{p.day.used} today</p>
						{/if}
						{#if p.day.resetsAt}
							<p class="text-muted-foreground">resets <LocalTime iso={p.day.resetsAt} /></p>
						{/if}
						<p class="text-(length:--font-size-meta) text-muted-foreground tabular-nums">
							{p.minute.used} / {p.minute.limit} this minute
						</p>
						{#if p.pauseReason}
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
						{#if p.held > 0}
							<p>{p.held} held</p>
						{/if}
					{/if}
				</li>
			{/each}
		</ul>
	</Card.Content>
</Card.Root>
