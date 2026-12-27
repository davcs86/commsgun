<script lang="ts">
	import { onMount, tick, untrack } from 'svelte';
	import { browser } from '$app/env';
	import { enhance, type SubmitFunction } from '$app/forms';
	import {
		Alert,
		Button,
		Field,
		FormActions,
		FormCancel,
		FormFrame,
		Input,
		PageHeader,
		RadioGroup,
		closeDrawer,
		failedSave,
		isEmbed,
		loadAgain,
		once,
		stillAt,
		toast
	} from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../lib/app.js';
	import ApiError from '../../../lib/components/ApiError.svelte';
	import { PROBE_TITLE, failedProbe, probeFailure, validDestination } from '../../../lib/probe.js';
	import { CHANNEL_LABELS, type Channel, type ProbeChannel } from '../../../lib/types.js';
	import type { ActionData, PageProps } from './$types';
	import { Probe, lastProbe } from './last-probe.svelte.js';

	let { data, form }: Pick<PageProps, 'data' | 'form'> = $props();

	const embed = isEmbed();
	const last = untrack(() => lastProbe(data, form));
	let choices = $state<HTMLElement | null>(null);
	const options = $derived(last.options);
	const probe = $derived(options.ok && options.data.available ? options.data : null);
	const app = $derived(probe?.app ?? 'ops');
	const firstEnabled = $derived(probe?.channels.find((c) => c.enabled)?.channel ?? 'email');

	let chosen = $state(last.probe?.channel);
	const channel = $derived<Channel>(chosen ?? firstEnabled);
	let to = $state(last.probe?.to ?? '');
	// Forward opens a sheet with the data it had, and with them a key that was used.
	let newKey = $state(browser ? crypto.randomUUID() : untrack(() => data.key));
	/** The last probe, while the form holds its content: it is told here, and goes out with its own key. */
	const known = $derived(
		last.probe?.channel === channel && last.probe.to === to.trim() ? last.probe : null
	);
	const result = $derived(known?.result);
	let badDestination = $state(false);
	let hydrated = $state(false);
	let toInput = $state<HTMLInputElement | null>(null);
	let closeButton = $state<HTMLElement | null>(null);

	onMount(() => {
		hydrated = true;
	});

	const sent = $derived(result?.kind === 'queued');
	const current = $derived(probe?.channels.find((c) => c.channel === channel) ?? null);
	const invalidTo = $derived(badDestination || (result?.kind === 'invalid' && result.field === 'to'));
	const toError = $derived(
		invalidTo
			? channel === 'sms'
				? 'Enter a number in international format, for example +15551234567.'
				: 'Enter one valid email address.'
			: undefined
	);
	// Drawn by the server: without JavaScript nothing else tells it.
	const drawn = untrack(() =>
		form && !invalidTo ? probeFailure(form.result, app, form.lost) : null
	);

	// Tells what became of the probe in the form, also as the form opens; a toast is then of an older try.
	$effect(() => {
		if (!known || !result) return;
		last.told = result;
		toast.dismiss();
		const failure = probeFailure(result, app, known.lost);
		// Once the sheet that the form opened in takes a failure, and Close is drawn.
		void tick().then(() => {
			if (invalidTo) toInput?.focus();
			else if (failure) failedSave(failure);
			else closeButton?.focus();
		});
	});

	function describe(c: ProbeChannel): string {
		if (!c.enabled) return `Not enabled for app ${probe?.app}`;
		const [only, ...more] = c.providerLabels;
		if (!only) return 'No provider: held, not delivered';
		return more.length ? `Providers in turn: ${c.providerLabels.join(', ')}` : `Provider: ${only}`;
	}

	// After a probe that was sent, an edit begins another one, also where it ends with the same words.
	function edited() {
		badDestination = false;
		if (last.probe?.result?.kind === 'queued') last.probe = null;
	}

	const submit: SubmitFunction = once(({ cancel, formData }) => {
		if (!validDestination(channel, to.trim())) {
			badDestination = true;
			toInput?.focus();
			return cancel();
		}
		const mine = known ?? new Probe(data.username, channel, to.trim(), newKey);
		const answered = mine.send();
		last.probe = mine;
		newKey = crypto.randomUUID();
		// In the place of the key that once gives each form, which an edit would not change.
		formData.set('idempotency-key', mine.key);
		const online = navigator.onLine;
		const arrived = stillAt();
		return async ({ result: res }) => {
			const answer =
				res.type === 'success' || res.type === 'failure' ? (res.data as ActionData) : null;
			const became = answer?.result ?? failedProbe(res, online);
			// A navigation under way ends first.
			await arrived();
			if (answer?.options) last.options = answer.options;
			if (!answered(became)) return;
			if (became.kind === 'queued') loadAgain();
			await tick();
			// A form that holds the probe has told it by now.
			if (last.told === became) return;
			const failure = probeFailure(became, app, mine.lost);
			if (failure) toast.failure(failure);
			else if (became.kind === 'queued')
				toast(became.held ? 'Probe accepted and held' : 'Probe queued');
		};
	});

	async function reload(e: MouseEvent) {
		e.preventDefault();
		await last.tryAgain(embed);
		await tick();
		(toInput ?? choices?.querySelector('a'))?.focus();
	}
</script>

<FormFrame
	documentTitle="{PROBE_TITLE} · {appName}"
	answer={drawn && { message: `${drawn.title} ${drawn.sentence}` }}
>
	{#snippet chrome()}
		<PageHeader title={PROBE_TITLE} back={{ href: '/', label: 'Overview' }} />
	{/snippet}
	<div class="flex flex-col gap-3.5">
		<p class="text-muted-foreground">
			Sends a fixed test message as app {app}. The subject and body cannot be changed.
		</p>
		{#if !options.ok}
			<div bind:this={choices}>
				{#key options}
					<ApiError
						reason={options.reason}
						what="the choices"
						cannot="send probes"
						retryHref="/probe"
						onretry={reload}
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
				<input type="hidden" name="idempotency-key" value={known?.key ?? newKey} />
				{#if known?.lost}<input type="hidden" name="lost" value={known.to} />{/if}
				<!-- Options reloaded after a refusal replace these, whatever the page holds. -->
				{#key options}
					{#each probe.channels as c (c.channel)}
						<input type="hidden" name="provider_{c.channel}" value={c.provider ?? ''} />
					{/each}
				{/key}
				<RadioGroup.Root
					name="channel"
					legend="Message type"
					value={channel}
					onValueChange={(value) => {
						chosen = value as Channel;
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

				<FormActions>
					<!-- An edit brings Send back; without JavaScript there is no edit to wait for, so it stays. -->
					{#if !(sent && hydrated)}
						<Button type="submit" size="lg" disabled={hydrated && !current?.enabled}>Send</Button>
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
				</FormActions>
			</form>
		{/if}
	</div>
</FormFrame>
