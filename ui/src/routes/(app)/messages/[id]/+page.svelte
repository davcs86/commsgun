<script lang="ts">
	import { page } from '$app/state';
	import { Alert, Card, PageHeader } from '@hom3lab/tenant-kit-ui';
	import ApiError from '../../../../lib/components/ApiError.svelte';
	import LocalTime from '../../../../lib/components/LocalTime.svelte';
	import StateBadge from '../../../../lib/components/StateBadge.svelte';
	import { formatBytes } from '../../../../lib/format.js';
	import { channelLabel, type Message } from '../../../../lib/types.js';

	let { data } = $props();

	const here = $derived(page.url.pathname + page.url.search);
	const capitalize = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);
	const HELD_CHANNEL: Record<string, string> = { email: 'email', sms: 'SMS' };
	const timelineId = $props.id();
	const attemptsId = `${timelineId}-attempts`;

	function timeline(m: Message) {
		const steps: { label: string; iso: string }[] = [];
		if (m.createdAt) steps.push({ label: 'Enqueued', iso: m.createdAt });
		if (m.sentAt) steps.push({ label: 'Sent', iso: m.sentAt });
		if (m.finalAt) steps.push({ label: capitalize(m.state), iso: m.finalAt });
		return steps;
	}

	function fields(m: Message) {
		return [
			{ label: 'ID', text: m.id },
			{ label: 'Request ID', text: m.requestId },
			{ label: 'App', text: m.app },
			{ label: 'Recipient', text: m.recipient },
			{ label: 'Sender', text: m.sender },
			{ label: 'Source IP', text: m.sourceIp || '—' },
			{
				label: 'Provider',
				text: m.provider
					? m.providerMessageId
						? `${m.provider} · ${m.providerMessageId}`
						: m.provider
					: '—'
			},
			{ label: 'Attempts', text: String(m.attempts) },
			{ label: 'Error type', text: m.errorType ?? '—' },
			{ label: 'Body size', text: formatBytes(m.bodyBytes) }
		];
	}

	function times(m: Message) {
		return [
			{ label: 'Created', iso: m.createdAt },
			{ label: 'Sent', iso: m.sentAt },
			{ label: 'Final', iso: m.finalAt },
			{ label: 'Expires', iso: m.expiresAt },
			{ label: 'Next attempt', iso: m.nextAttemptAt }
		].filter((t): t is { label: string; iso: string } => t.iso !== null);
	}
</script>

<svelte:head><title>Message</title></svelte:head>

<PageHeader title="Message" back={{ href: '/messages', label: 'Messages' }} />

{#if !data.detail.ok}
	<div class="max-w-180"><ApiError reason={data.detail.reason} retryHref={here} /></div>
{:else if data.detail.data.message}
	{@const m = data.detail.data.message}
	{@const attempts = data.detail.data.attempts}
	<div
		class="grid max-w-180 grid-cols-1 gap-4.5 xl:mx-auto xl:w-230 xl:max-w-none xl:grid-cols-2 xl:gap-x-6"
	>
		<div class="flex min-w-0 flex-col gap-4.5">
			<p class="flex flex-wrap items-center gap-2">
				<StateBadge state={m.state} />
				<span class="text-muted-foreground">{channelLabel(m.channel)}</span>
			</p>
			{#if m.holdReason === 'no_provider'}
				<Alert.Root data-testid="held">
					<Alert.Title>
						Held: no {HELD_CHANNEL[m.channel] ?? m.channel} provider configured
					</Alert.Title>
					{#if m.expiresAt}
						<Alert.Description>Expires <LocalTime iso={m.expiresAt} /></Alert.Description>
					{/if}
				</Alert.Root>
			{/if}
			<Card.Root>
				<Card.Content>
					<dl data-testid="metadata" class="grid gap-3 sm:grid-cols-2">
						{#each fields(m) as f (f.label)}
							<div class="min-w-0">
								<dt class="text-(length:--font-size-meta) text-muted-foreground">{f.label}</dt>
								<dd class="wrap-anywhere">{f.text}</dd>
							</div>
						{/each}
						{#each times(m) as t (t.label)}
							<div class="min-w-0">
								<dt class="text-(length:--font-size-meta) text-muted-foreground">{t.label}</dt>
								<dd><LocalTime iso={t.iso} /></dd>
							</div>
						{/each}
					</dl>
				</Card.Content>
			</Card.Root>
		</div>
		<div class="flex min-w-0 flex-col gap-4.5">
			<Card.Root role="region" aria-labelledby={timelineId}>
				<Card.Header><Card.Title id={timelineId}>Timeline</Card.Title></Card.Header>
				<Card.Content>
					<ol data-testid="timeline" class="flex flex-col gap-1">
						{#each timeline(m) as step (step.label)}
							<li class="flex flex-wrap items-baseline gap-x-2">
								<span class="font-(--control-weight)">{step.label}</span>
								<span class="text-(length:--font-size-secondary) text-muted-foreground">
									<LocalTime iso={step.iso} />
								</span>
							</li>
						{/each}
					</ol>
				</Card.Content>
			</Card.Root>
			<Card.Root role="region" aria-labelledby={attemptsId}>
				<Card.Header><Card.Title id={attemptsId}>Attempts</Card.Title></Card.Header>
				<Card.Content>
					{#if attempts.length === 0}
						<p class="text-muted-foreground">No attempts yet</p>
					{:else}
						<ol class="flex flex-col">
							{#each attempts as a (a.n)}
								<li
									data-testid="attempt"
									class="flex min-w-0 flex-col gap-1 border-b py-2 last:border-b-0"
								>
									<div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
										<span class="font-(--control-weight)">Attempt {a.n}</span>
										{#if a.startedAt}
											<span class="text-(length:--font-size-secondary) text-muted-foreground">
												<LocalTime iso={a.startedAt} />
											</span>
										{/if}
										<span class="text-(length:--font-size-secondary) tabular-nums">
											{a.durationMs} ms
										</span>
									</div>
									<p class="text-(length:--font-size-secondary) wrap-anywhere">
										<span class="font-(--control-weight)">{a.outcome}</span>
										{#if a.errorType}<span> · {a.errorType}</span>{/if}
										{#if a.providerStatus !== null}<span> · HTTP {a.providerStatus}</span>{/if}
										{#if a.providerError}<span> · {a.providerError}</span>{/if}
									</p>
									{#if a.message}
										<p
											class="text-(length:--font-size-secondary) wrap-anywhere text-muted-foreground"
										>
											{a.message}
										</p>
									{/if}
								</li>
							{/each}
						</ol>
					{/if}
				</Card.Content>
			</Card.Root>
		</div>
	</div>
{/if}
