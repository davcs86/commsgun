<script lang="ts">
	import { onMount, tick, untrack } from 'svelte';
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
		SENTENCES,
		closeDrawer,
		failedSave,
		isEmbed,
		loadAgain,
		once,
		saveFailure,
		stillAt,
		toast
	} from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../lib/app.js';
	import ApiError from '../../../lib/components/ApiError.svelte';
	import {
		NOT_SENT,
		PROBE_TITLE,
		failedProbe,
		probeFailure,
		validDestination,
		type ProbeResult
	} from '../../../lib/probe.js';
	import { CHANNEL_LABELS, type Channel, type ProbeChannel } from '../../../lib/types.js';
	import type { ActionData, PageProps } from './$types';
	import { reloadChoices, unanswered } from './in-sheet.js';

	let { data, form }: Pick<PageProps, 'data' | 'form'> = $props();

	const embed = isEmbed();
	const kept = unanswered();
	const before = kept?.probe ?? null;
	const got = $derived(form ?? before);
	// Replaced inside the sheet by what Try again loads.
	let loaded = $derived(data);
	let retries = 0;
	let choices = $state<HTMLElement | null>(null);
	const options = $derived(got?.options ?? loaded.options);
	const probe = $derived(options.ok && options.data.available ? options.data : null);
	const app = $derived(probe?.app ?? 'ops');
	const firstEnabled = $derived(probe?.channels.find((c) => c.enabled)?.channel ?? 'email');

	// Overridden while the person edits; a new answer from the server replaces them.
	let channel = $derived<Channel>(got?.values?.channel ?? firstEnabled);
	let to = $derived(got?.values?.to ?? '');
	// SvelteKit keeps a page's data for the next sheet, and with it the key of the one before.
	let key = $derived(got?.key ?? (embed ? crypto.randomUUID() : data.key));
	let result = $derived<ProbeResult | null>(got?.result ?? null);
	let hydrated = $state(false);
	let toInput = $state<HTMLInputElement | null>(null);
	let closeButton = $state<HTMLElement | null>(null);

	const failureOf = (r: ProbeResult | undefined) => r && probeFailure(r, app);
	// Drawn by the server: without JavaScript nothing else tells it.
	const drawn = untrack(() => failureOf(form?.result));

	onMount(async () => {
		hydrated = true;
		// Once the sheet it opened in takes a failure.
		await tick();
		const failure = failureOf(before?.result);
		if (failure) failedSave(failure);
	});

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

	const submit: SubmitFunction = once(({ cancel, formData, formElement }) => {
		const values = { channel, to: to.trim() };
		if (!validDestination(values.channel, values.to)) {
			result = { kind: 'invalid', field: 'to' };
			toInput?.focus();
			return cancel();
		}
		// The probe's own key, which an edit renews; once would keep the form's until a probe is sent.
		formData.set('idempotency-key', key);
		const tried = { values, key, options: got?.options };
		const online = navigator.onLine;
		const here = stillAt(formElement);
		return async ({ result: res, update }) => {
			const answered = res.type === 'success' || res.type === 'failure';
			const answer: NonNullable<ActionData> = answered
				? (res.data as NonNullable<ActionData>)
				: { ...tried, result: failedProbe(saveFailure(res, online)?.outcome, res.status) };
			const failure = failureOf(answer.result);
			if (kept) kept.probe = answer.result.kind === 'no_answer' ? answer : null;
			if (answer.result.kind === 'queued') loadAgain();
			if (!(await here())) {
				if (answer.result.kind === 'queued')
					toast(answer.result.held ? 'Probe accepted and held' : 'Probe queued');
				else toast.failure(failure ?? { title: NOT_SENT, sentence: SENTENCES.notAccepted });
				return;
			}
			if (answered) await update({ reset: false, refreshAll: false });
			else result = answer.result;
			if (failure) failedSave(failure);
			// Typed while this one was on its way.
			if (channel !== values.channel || to.trim() !== values.to) edited();
			await tick();
			if (invalidTo) toInput?.focus();
			// Send, which had the focus, is gone.
			else if (sent) closeButton?.focus();
		};
	});

	async function reload(e: MouseEvent) {
		e.preventDefault();
		// Another object even when nothing came: the alert is then a new one, which is announced again.
		loaded = { ...((await reloadChoices(++retries)) ?? loaded) };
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
				{#key loaded}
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
				<input type="hidden" name="idempotency-key" value={key} />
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
