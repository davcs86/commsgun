<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { enhance, type SubmitFunction } from '$app/forms';
	import { refreshAll } from '$app/navigation';
	import {
		Alert,
		Button,
		Field,
		FormCancel,
		FormFrame,
		Input,
		PageHeader,
		RadioGroup,
		closeDrawer,
		isEmbed
	} from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../lib/app.js';
	import ApiError from '../../../lib/components/ApiError.svelte';
	import {
		failedProbe,
		probeFailure,
		validDestination,
		type ProbeResult
	} from '../../../lib/probe.js';
	import { CHANNEL_LABELS, type Channel, type ProbeChannel } from '../../../lib/types.js';
	import type { ActionData, PageProps } from './$types';
	import { PROBE_TITLE, reloadProbe } from './sheet.js';

	let {
		data,
		form,
		answer = $bindable(null)
	}: Pick<PageProps, 'data' | 'form'> & {
		/** The answer to the last probe sent from here; form is the one of a page without JavaScript. */
		answer?: ActionData;
	} = $props();

	const embed = isEmbed();
	// The choices loaded again inside the sheet, after they could not be loaded with it.
	let reloaded = $state.raw<typeof data | null>(null);
	let retries = 0;
	let choices = $state<HTMLElement | null>(null);
	const got = $derived(answer ?? form);
	const options = $derived(got?.options ?? (reloaded ?? data).options);
	const probe = $derived(options.ok && options.data.available ? options.data : null);
	const firstEnabled = $derived(probe?.channels.find((c) => c.enabled)?.channel ?? 'email');

	// Overridden while the person edits; a new answer from the server replaces them.
	let channel = $derived<Channel>(got?.values?.channel ?? firstEnabled);
	let to = $derived(got?.values?.to ?? '');
	let key = $derived(got?.key ?? (reloaded ?? data).key);
	let result = $derived<ProbeResult | null>(got?.result ?? null);
	let sending = $state(false);
	let hydrated = $state(false);
	let toInput = $state<HTMLInputElement | null>(null);
	let sendButton = $state<HTMLElement | null>(null);
	let closeButton = $state<HTMLElement | null>(null);
	let closed = false;

	onMount(() => {
		hydrated = true;
		return () => {
			closed = true;
		};
	});

	const failure = $derived(result && probeFailure(result, probe?.app ?? 'ops'));
	const sent = $derived(result?.kind === 'queued');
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
		const online = navigator.onLine;
		const tried = { values: { channel, to: to.trim() }, key, options: got?.options };
		return async ({ result: res, update }) => {
			sending = false;
			if (res.type === 'redirect') return update();
			const next =
				res.type === 'error'
					? { ...tried, result: failedProbe(res.status ?? answered(res.error), online) }
					: (res.data as ActionData);
			// The sheet that waited for it is gone, and the next one has a probe of its own.
			if (!closed) answer = next;
			await tick();
			if (invalidTo) toInput?.focus();
			// Send, which had the focus, is gone.
			else if (sent) closeButton?.focus();
			// Send was disabled meanwhile, which drops the focus.
			else if (document.activeElement === document.body) sendButton?.focus();
			if (res.type === 'success') await refreshAll();
		};
	};

	// The status of an answer that is not the app's. SvelteKit gives a request without an answer 500 of its own.
	const answered = (error: App.Error) => (error.status === 500 ? undefined : error.status);

	async function reload(e: MouseEvent) {
		e.preventDefault();
		const again = await reloadProbe(++retries);
		// Another object even when nothing came: the alert is then a new one, which is announced again.
		reloaded = { ...((again as typeof data | null) ?? reloaded ?? data) };
		await tick();
		(toInput ?? choices?.querySelector('a'))?.focus();
	}
</script>

<FormFrame documentTitle="{PROBE_TITLE} · {appName}">
	{#snippet chrome()}
		<PageHeader title={PROBE_TITLE} back={{ href: '/', label: 'Overview' }} />
	{/snippet}
	<div class="flex flex-col gap-3.5">
		{#if failure}
			<Alert.Root variant="destructive">
				<Alert.Description>
					{#if failure.lead}<strong>Couldn't send.</strong>{/if}
					{failure.text}
				</Alert.Description>
			</Alert.Root>
		{/if}
		<p class="text-muted-foreground">
			Sends a fixed test message as app {probe?.app ?? 'ops'}. The subject and body cannot be
			changed.
		</p>
		{#if !options.ok}
			<div bind:this={choices}>
				{#key reloaded}
					<ApiError
						reason={options.reason}
						what="the choices"
						cannot="send probes"
						retryHref="/probe"
						onretry={embed ? reload : undefined}
					/>
				{/key}
			</div>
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
					{/if}
				</div>

				<div class="grid grid-cols-[repeat(auto-fit,minmax(9.375rem,1fr))] gap-2">
					<!-- An edit brings Send back; without JavaScript there is no edit to wait for, so it stays. -->
					{#if !(sent && hydrated)}
						<Button
							type="submit"
							size="lg"
							disabled={sending || (hydrated && !current?.enabled)}
							aria-busy={sending}
							bind:ref={sendButton}
						>
							Send
						</Button>
					{/if}
					{#if !sent}
						<FormCancel href="/" />
					{:else if embed}
						<Button variant="outline" size="lg" onclick={closeDrawer} bind:ref={closeButton}>
							Close
						</Button>
					{:else}
						<Button variant="outline" size="lg" href="/" bind:ref={closeButton}>Close</Button>
					{/if}
				</div>
			</form>
		{/if}
	</div>
</FormFrame>
