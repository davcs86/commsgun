<script lang="ts">
	import { Alert } from '@hom3lab/tenant-kit-ui';
	import { atTime } from '../time.js';
	import { channelLabel, errorLabel, type Attempt, type Message } from '../types.js';
	import { pageZone } from '../zone.svelte.js';

	// Why a message is not where it should be: one alert for each state that needs one.
	let { message: m, attempts, now }: { message: Message; attempts: Attempt[]; now: Date } =
		$props();

	const zone = pageZone();
	const at = (iso: string | null) => (iso ? ` ${atTime(new Date(iso), now, zone.current)}` : '');
	const last = $derived(attempts.reduce<Attempt | null>((a, b) => (a && a.n > b.n ? a : b), null));

	type Told = { lead: string; text?: string; provider?: string; final: boolean };

	/** The last attempt's error, and the provider's own words when it answered. */
	const lastError = (): Pick<Told, 'text' | 'provider'> =>
		last?.errorType
			? {
					text: `${errorLabel(last.errorType)}${last.providerStatus === null ? '' : ` (HTTP ${last.providerStatus})`}.`,
					provider: last.providerStatus === null ? undefined : last.message
				}
			: {};
	const count = (n: number) => `${n} ${n === 1 ? 'attempt' : 'attempts'}`;
	const noReason = $derived(
		m.providerMessageId
			? 'commsgun was given no reason: look it up at the provider with the id below.'
			: 'commsgun was given no reason.'
	);

	function told(): Told | null {
		if (m.state === 'failed') {
			if (last && last.outcome !== 'accepted')
				return { lead: `Failed after ${count(m.attempts)}.`, ...lastError(), final: true };
			const text = `The provider accepted this message and later refused it. ${noReason}`;
			return { lead: `Failed${at(m.finalAt)}.`, text: last ? text : undefined, final: true };
		}
		if (m.state === 'bounced') {
			const text = `The provider accepted this message and could not deliver it. ${noReason}`;
			return { lead: `Bounced${at(m.finalAt)}.`, text, final: true };
		}
		if (m.state === 'complained')
			return { lead: `The recipient marked this message as spam${at(m.finalAt)}.`, final: true };
		if (m.state === 'expired') {
			const after = m.attempts > 0 ? ` after ${count(m.attempts)}` : '';
			const { text = '', provider } = lastError();
			const expired = `It expired${at(m.finalAt ?? m.expiresAt)}${after}.`;
			return { lead: 'Not sent in time.', text: `${expired} ${text}`, provider, final: true };
		}
		if (m.state === 'queued' && last && last.outcome !== 'accepted') {
			const { text = '', provider } = lastError();
			const next =
				m.nextAttemptAt && new Date(m.nextAttemptAt) > now ? `Next try${at(m.nextAttemptAt)}. ` : '';
			return { lead: `Attempt ${last.n} failed.`, text: `${next}${text}`, provider, final: false };
		}
		return null;
	}

	const alert = $derived(told());
</script>

{#if m.holdReason === 'no_provider'}
	<Alert.Root data-testid="held">
		<Alert.Title>
			Held: no {m.channel === 'email' ? 'email' : channelLabel(m.channel)} provider configured
		</Alert.Title>
		{#if m.expiresAt}
			<Alert.Description>Expires{at(m.expiresAt)}</Alert.Description>
		{/if}
	</Alert.Root>
{:else if alert}
	<Alert.Root variant={alert.final ? 'destructive' : 'default'} data-testid="reason">
		<Alert.Description class="wrap-anywhere">
			<strong>{alert.lead}</strong>
			{alert.text}
			{#if alert.provider}<p>{alert.provider}</p>{/if}
		</Alert.Description>
	</Alert.Root>
{/if}
