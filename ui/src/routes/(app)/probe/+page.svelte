<script lang="ts">
	import { onMount } from 'svelte';
	import { enhance, type SubmitFunction } from '$app/forms';
	import {
		Alert,
		Button,
		Field,
		FormCancel,
		FormFrame,
		Input,
		PageHeader,
		RadioGroup
	} from '@hom3lab/tenant-kit-ui';
	import ApiError from '../../../lib/components/ApiError.svelte';
	import { formatWait, validDestination, type ProbeResult } from '../../../lib/probe.js';
	import { CHANNEL_LABELS, type Channel, type ProbeChannel } from '../../../lib/types.js';
	import { PROBE_TITLE } from './sheet.js';

	let { data, form } = $props();

	const options = $derived(form?.options ?? data.options);
	const probe = $derived(options.ok && options.data.available ? options.data : null);
	const firstEnabled = $derived(probe?.channels.find((c) => c.enabled)?.channel ?? 'email');

	// Overridden while the person edits; a new answer from the server replaces them.
	let channel = $derived<Channel>(form?.values?.channel ?? firstEnabled);
	let to = $derived(form?.values?.to ?? '');
	let key = $derived(form?.key ?? data.key);
	let result = $derived<ProbeResult | null>(form?.result ?? null);
	let sending = $state(false);
	let hydrated = $state(false);
	let toInput = $state<HTMLInputElement | null>(null);

	onMount(() => {
		hydrated = true;
	});

	const current = $derived(probe?.channels.find((c) => c.channel === channel) ?? null);
	const invalidTo = $derived(result?.kind === 'invalid' && result.field === 'to');
	const toError = $derived(
		invalidTo
			? channel === 'sms'
				? 'Enter a number in international format, for example +15551234567.'
				: 'Enter one valid email address.'
			: undefined
	);

	function describe(c: ProbeChannel): string {
		if (!c.enabled) return `Not enabled for app ${probe?.app}`;
		return c.provider ? `Provider: ${c.provider}` : 'No provider: held, not delivered';
	}

	// A changed probe is a new one: it takes a new key, and the last answer goes.
	function edited() {
		result = null;
		key = crypto.randomUUID();
	}

	const submit: SubmitFunction = ({ cancel }) => {
		if (sending) return cancel();
		if (!validDestination(channel, to.trim())) {
			result = { kind: 'invalid', field: 'to' };
			toInput?.focus();
			return cancel();
		}
		sending = true;
		return async ({ result: answer, update }) => {
			sending = false;
			if (answer.type === 'error') {
				result = { kind: answer.status === 503 ? 'unavailable' : 'error' };
				return;
			}
			await update({ reset: false, invalidateAll: answer.type === 'success' });
			if (invalidTo) toInput?.focus();
		};
	};
</script>

<FormFrame documentTitle={PROBE_TITLE}>
	{#snippet chrome()}
		<PageHeader title={PROBE_TITLE} back={{ href: '/', label: 'Overview' }} />
	{/snippet}
	<div class="flex flex-col gap-3.5">
		<p class="text-muted-foreground">
			Sends a fixed test message as app {probe?.app ?? 'ops'}. The subject and body cannot be
			changed.
		</p>
		{#if !options.ok}
			<ApiError reason={options.reason} retryHref="/probe" />
		{:else if !probe}
			<Alert.Root variant="destructive">
				<Alert.Title>
					App {options.data.app} is not configured, so probes cannot be sent.
				</Alert.Title>
			</Alert.Root>
		{:else}
			<form
				method="POST"
				action="/probe"
				class="flex flex-col gap-3.5"
				novalidate
				use:enhance={submit}
			>
				<input type="hidden" name="key" value={key} />
				<!-- Options reloaded after a refusal replace these, whatever the page holds. -->
				{#key options}
					{#each probe.channels as c (c.channel)}
						<input type="hidden" name="provider_{c.channel}" value={c.provider ?? ''} />
					{/each}
				{/key}
				<RadioGroup.Root
					name="channel"
					legend="Message type"
					bind:value={channel}
					onValueChange={() => {
						to = '';
						edited();
					}}
				>
					{#each probe.channels as c (c.channel)}
						<RadioGroup.Item value={c.channel} disabled={!c.enabled} description={describe(c)}>
							{CHANNEL_LABELS[c.channel]}
						</RadioGroup.Item>
					{/each}
				</RadioGroup.Root>
				{#if current && !current.provider}
					<p class="text-muted-foreground">
						No {CHANNEL_LABELS[channel]} provider is configured. The message will be accepted and held,
						not delivered.
					</p>
				{/if}
				<Field
					label={channel === 'sms' ? 'Destination phone number' : 'Destination email'}
					hint={current?.sender ? `From: ${current.sender}` : undefined}
					error={toError}
				>
					{#snippet children(control)}
						<Input
							{...control}
							name="to"
							type={channel === 'sms' ? 'tel' : 'email'}
							inputmode={channel === 'sms' ? 'tel' : 'email'}
							autocomplete="off"
							autocapitalize="off"
							spellcheck={false}
							placeholder={channel === 'sms' ? '+15551234567' : 'you@example.com'}
							bind:value={to}
							bind:ref={toInput}
							oninput={edited}
						/>
					{/snippet}
				</Field>

				<!-- Always rendered: a live region that appears together with its text is not announced. -->
				<div role="status" aria-live="polite">
					{#if result?.kind === 'queued'}
						<p>
							{result.held ? 'Probe accepted and held.' : 'Probe queued.'}
							<a
								class="inline-flex min-h-(--target-min) items-center font-(--control-weight) text-primary-ink underline underline-offset-4"
								href="/messages/{encodeURIComponent(result.messageId)}"
							>
								View message
							</a>
						</p>
					{:else if result?.kind === 'rate_limited'}
						<p class="text-destructive">
							{result.window === 'day'
								? `The ${probe.app} daily limit is reached.`
								: `The ${probe.app} per-minute limit is reached.`}
							Try again in {formatWait(result.retryAfterSeconds)}.
						</p>
					{:else if result?.kind === 'invalid' && result.field === 'from'}
						<p class="text-destructive">App {probe.app} has no default sender configured.</p>
					{:else if result?.kind === 'stale'}
						<p class="text-destructive">
							The configuration changed. Options were reloaded; check them and send again.
						</p>
					{:else if result?.kind === 'unavailable'}
						<p class="text-destructive">The API is unavailable. Try again.</p>
					{:else if result && !invalidTo}
						<p class="text-destructive">The probe could not be sent.</p>
					{/if}
				</div>

				<div class="grid grid-cols-[repeat(auto-fit,minmax(9.375rem,1fr))] gap-2">
					<Button
						type="submit"
						size="lg"
						disabled={sending || (hydrated && !current?.enabled)}
						aria-busy={sending}
					>
						Send
					</Button>
					<FormCancel href="/" />
				</div>
			</form>
		{/if}
	</div>
</FormFrame>
