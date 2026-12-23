<script lang="ts">
	import { page } from '$app/state';
	import { Card, PageHeader } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../../lib/app.js';
	import ApiError from '../../../../lib/components/ApiError.svelte';
	import MessageAlert from '../../../../lib/components/MessageAlert.svelte';
	import StateBadge from '../../../../lib/components/StateBadge.svelte';
	import ZoneName from '../../../../lib/components/ZoneName.svelte';
	import { messagesHref } from '../../../../lib/filters.js';
	import { formatBytes, formatDuration } from '../../../../lib/format.js';
	import { stamps } from '../../../../lib/time.js';
	import {
		channelLabel,
		errorLabel,
		stateLabel,
		type Attempt,
		type Message
	} from '../../../../lib/types.js';
	import { pageZone } from '../../../../lib/zone.svelte.js';

	let { data } = $props();

	const zone = pageZone();
	const here = $derived(page.url.pathname + page.url.search);
	const back = $derived(messagesHref(page.url.searchParams.get('list')));
	const timelineId = $props.id();
	const attemptsId = `${timelineId}-attempts`;

	/** Each item with its time in words; items must be in the order they are shown. */
	function stamped<T extends { iso: string }>(items: T[]) {
		const dates = items.map((i) => new Date(i.iso));
		const times = stamps(dates, data.now, zone.current);
		return items.map((item, i) => ({ ...item, time: times[i] }));
	}

	function timeline(m: Message) {
		// A held message is not tried while it is held, and a time that has passed is no plan.
		const next = m.state === 'queued' && !m.holdReason ? m.nextAttemptAt : null;
		const steps = [
			{ label: 'Enqueued', iso: m.createdAt },
			{ label: 'Sent', iso: m.sentAt },
			{ label: stateLabel(m.state), iso: m.finalAt },
			{ label: 'Next attempt', iso: next && new Date(next) > data.now ? next : null },
			{ label: 'Expires', iso: m.state === 'expired' ? null : m.expiresAt }
		].filter((s): s is { label: string; iso: string } => s.iso !== null);
		return stamped(steps.sort((a, b) => Date.parse(a.iso) - Date.parse(b.iso)));
	}

	const newestFirst = (attempts: Attempt[]) =>
		stamped(attempts.map((a) => ({ ...a, iso: a.startedAt ?? '' })).sort((a, b) => b.n - a.n));

	const detail = (a: Attempt) =>
		[
			a.outcome,
			a.errorType,
			a.providerStatus === null ? null : `HTTP ${a.providerStatus}`,
			a.providerError
		]
			.filter(Boolean)
			.join(' · ');

	const fields = (m: Message) =>
		[
			{ label: 'App', text: m.app },
			{ label: 'Sender', text: m.sender },
			{ label: 'Provider', text: m.provider },
			{ label: 'Attempts', text: String(m.attempts) },
			{ label: 'Error type', text: m.errorType && errorLabel(m.errorType) },
			{ label: 'Source IP', text: m.sourceIp },
			{ label: 'Body size', text: formatBytes(m.bodyBytes) },
			{ label: 'Provider message ID', text: m.providerMessageId, long: true },
			{ label: 'Request ID', text: m.requestId, long: true },
			{ label: 'ID', text: m.id, long: true }
		].filter((f) => f.text);
</script>

<svelte:head><title>Message · {appName}</title></svelte:head>

<div
	class="grid max-w-180 grid-cols-1 gap-4.5 xl:mx-auto xl:w-230 xl:max-w-none xl:grid-cols-2 xl:gap-x-6"
>
	<div class="flex min-w-0 flex-col gap-4.5 xl:col-span-2">
		<PageHeader title="Message" back={{ href: back, label: 'Messages' }} class="pb-0" />
		{#if !data.detail.ok}
			<ApiError reason={data.detail.reason} what="the message" retryHref={here} />
		{:else if data.detail.data.message}
			{@const m = data.detail.data.message}
			<div class="flex flex-col gap-1.5">
				<p class="flex flex-wrap items-center gap-2">
					<StateBadge state={m.state} />
					<span class="text-muted-foreground">{channelLabel(m.channel)}</span>
				</p>
				<p
					data-testid="recipient"
					class="text-(length:--font-size-section) font-(--control-weight) wrap-anywhere"
				>
					{m.recipient}
				</p>
			</div>
			<MessageAlert message={m} attempts={data.detail.data.attempts} now={data.now} />
		{/if}
	</div>
	{#if data.detail.ok && data.detail.data.message}
		{@const m = data.detail.data.message}
		{@const attempts = newestFirst(data.detail.data.attempts)}
		<div class="min-w-0">
			<Card.Root role="region" aria-labelledby={attemptsId}>
				<Card.Header><Card.Title id={attemptsId}>Attempts</Card.Title></Card.Header>
				<Card.Content>
					{#if attempts.length === 0}
						<p class="text-muted-foreground">No attempts yet</p>
					{:else}
						<ol reversed class="flex flex-col">
							{#each attempts as a (a.n)}
								<li
									data-testid="attempt"
									class="flex min-w-0 flex-col gap-1 border-b py-2 last:border-b-0"
								>
									<div class="flex flex-wrap items-baseline justify-between gap-x-3">
										<span>
											Attempt {a.n} ·
											<span class="font-(--control-weight)">
												{a.errorType ? errorLabel(a.errorType) : 'Accepted'}
											</span>
										</span>
										<span
											class="text-(length:--font-size-secondary) text-muted-foreground tabular-nums"
										>
											{#if a.startedAt}<time datetime={a.startedAt}>{a.time}</time> ·{/if}
											{formatDuration(a.durationMs)}
										</span>
									</div>
									<p
										class="text-(length:--font-size-secondary) wrap-anywhere text-muted-foreground"
									>
										{detail(a)}
									</p>
									{#if a.message}
										<p class="text-(length:--font-size-secondary) wrap-anywhere">{a.message}</p>
									{/if}
								</li>
							{/each}
						</ol>
					{/if}
				</Card.Content>
			</Card.Root>
		</div>
		<div class="flex min-w-0 flex-col gap-4.5">
			<Card.Root role="region" aria-labelledby={timelineId}>
				<Card.Header><Card.Title id={timelineId}>Timeline</Card.Title></Card.Header>
				<Card.Content class="flex flex-col gap-3">
					<ol data-testid="timeline" class="flex flex-col gap-1">
						{#each timeline(m) as step (step.label)}
							<li class="flex flex-wrap items-baseline justify-between gap-x-3">
								<span class="font-(--control-weight)">{step.label}</span>
								<time
									datetime={step.iso}
									class="text-(length:--font-size-secondary) text-muted-foreground tabular-nums"
								>
									{step.time}
								</time>
							</li>
						{/each}
					</ol>
					<p class="text-(length:--font-size-meta) text-muted-foreground">
						Times are in <ZoneName />
					</p>
				</Card.Content>
			</Card.Root>
			<Card.Root>
				<Card.Content>
					<dl data-testid="metadata" class="grid gap-3 sm:grid-cols-2">
						{#each fields(m) as f (f.label)}
							<div class={['min-w-0', f.long && 'sm:col-span-2']}>
								<dt class="text-(length:--font-size-meta) text-muted-foreground">{f.label}</dt>
								<dd class="wrap-anywhere">{f.text}</dd>
							</div>
						{/each}
					</dl>
				</Card.Content>
			</Card.Root>
		</div>
	{/if}
</div>
