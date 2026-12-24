import { SENTENCES, type SaveFailure } from '@hom3lab/tenant-kit-ui';
import { PROBE_DESTINATION_MAX, PROBE_KEY, PROVIDER_NAME } from './constants.js';
import { CHANNELS, type Channel } from './types.js';

/** The probe form's title: the sheet's and the page's. */
export const PROBE_TITLE = 'Send probe';

export type ProbeInput = { channel: Channel; to: string; provider: string | null; key: string };
export type ProbeResult =
	| { kind: 'queued'; messageId: string; held: boolean }
	| { kind: 'invalid'; field: 'to' | 'from' | 'other' }
	| { kind: 'rate_limited'; window: 'minute' | 'day'; retryAfterSeconds: number }
	| { kind: 'stale' }
	| { kind: 'unavailable' }
	| { kind: 'offline' }
	| { kind: 'no_answer' }
	| { kind: 'signed_out' }
	| { kind: 'someone_else' }
	| { kind: 'error' };

/** A failed SendProbe: the HTTP status toHttpError gives its code, and refusalOf's name and details. */
export type ProbeRefusal = {
	status: number;
	/** The API may have taken it: a connection was made, and what failed is not the API's answer. */
	unanswered?: boolean;
	name?: string;
	field?: string;
	quota?: string;
	retryAfterSeconds?: number;
};

// One bare address: no display name, whitespace or list separators. The API has the final say.
const EMAIL = /^[^\s<>"(),;:\\@]+@[^\s<>"(),;:\\@]+$/;
const E164 = /^\+[1-9][0-9]{1,14}$/;

export function validDestination(channel: Channel, to: string): boolean {
	if (to.length > PROBE_DESTINATION_MAX) return false;
	return (channel === 'sms' ? E164 : EMAIL).test(to);
}

/** The form's fields, or null when one is not what the form sends. */
export function parseProbeInput(form: FormData): ProbeInput | null {
	const get = (name: string) => form.get(name);
	const channel = get('channel');
	const to = get('to');
	const key = get('idempotency-key');
	if (!CHANNELS.some((c) => c === channel)) return null;
	if (typeof to !== 'string' || typeof key !== 'string' || !PROBE_KEY.test(key)) return null;
	// The provider the person saw for that channel; empty when it had none.
	const provider = get(`provider_${channel}`);
	if (typeof provider !== 'string' || (provider !== '' && !PROVIDER_NAME.test(provider)))
		return null;
	return { channel: channel as Channel, to: to.trim(), provider: provider || null, key };
}

/** The legacy probe's outcomes, by the refusal's status and error name (CG-05). */
export function refusedProbe(r: ProbeRefusal): ProbeResult {
	if (r.unanswered) return { kind: 'no_answer' };
	if (r.status === 400) {
		const field = r.field === 'to' ? 'to' : r.name === 'sender_required' ? 'from' : 'other';
		return { kind: 'invalid', field };
	}
	if (r.status === 429) {
		return {
			kind: 'rate_limited',
			window: r.quota === 'day' ? 'day' : 'minute',
			retryAfterSeconds: r.retryAfterSeconds && r.retryAfterSeconds > 0 ? r.retryAfterSeconds : 1
		};
	}
	if (r.status === 403 || r.name === 'provider_mismatch' || r.name === 'probe_app_missing') {
		return { kind: 'stale' };
	}
	return { kind: r.status === 503 ? 'unavailable' : 'error' };
}

/**
 * A send that brought back no result: how the kit reads it, and the status of the answer, if one came. A gateway that
 * fails does not know whether the message left, unless it says 503.
 */
export function failedProbe(outcome?: SaveFailure['outcome'], status = 0): ProbeResult {
	switch (outcome) {
		case 'offline':
			return { kind: 'offline' };
		case 'signed-out':
			return { kind: 'signed_out' };
		case 'someone-else':
			return { kind: 'someone_else' };
	}
	if (status === 503) return { kind: 'unavailable' };
	return { kind: outcome === 'no-answer' || status >= 500 ? 'no_answer' : 'error' };
}

/** The lead of a probe that was not sent: the kit's own says that something was not saved. */
export const NOT_SENT = "Couldn't send.";
const SERVER = "Something went wrong on our side and this wasn't sent. Try again in a moment.";

/** What the kit's alert says of a probe that was not sent; null when it was, or when its field says it. */
export function probeFailure(r: ProbeResult, app: string): SaveFailure | null {
	const notSent = (outcome: SaveFailure['outcome'], sentence: string): SaveFailure => ({
		outcome,
		title: NOT_SENT,
		sentence
	});
	switch (r.kind) {
		case 'queued':
			return null;
		case 'invalid':
			if (r.field === 'to') return null;
			return r.field === 'from'
				? notSent('conflict', `App ${app} has no default sender configured.`)
				: notSent('server-error', SERVER);
		case 'rate_limited': {
			const limit = r.window === 'day' ? 'daily' : 'per-minute';
			const wait = formatWait(r.retryAfterSeconds);
			return notSent(
				'too-many-attempts',
				`The ${app} ${limit} limit is reached. Try again in ${wait}.`
			);
		}
		case 'stale':
			return notSent(
				'conflict',
				'The configuration changed. Options were reloaded; check them and send again.'
			);
		case 'offline':
			return notSent(
				'offline',
				"No connection, so this wasn't sent. Try again when you're back online."
			);
		case 'no_answer':
			return {
				outcome: 'no-answer',
				title: 'No answer.',
				sentence: 'This may not be sent. Send again.'
			};
		case 'signed_out':
			return {
				...notSent(
					'signed-out',
					"You've been signed out, so this wasn't sent. Sign in, then send again."
				),
				offer: 'sign-in'
			};
		case 'someone_else':
			return { ...notSent('someone-else', SENTENCES.someoneElse), offer: 'reload' };
		default:
			return notSent('server-error', SERVER);
	}
}

// Rounds up, so the wait shown is never shorter than the real one.
export function formatWait(seconds: number): string {
	if (seconds < 60) return `${Math.max(1, Math.ceil(seconds))} s`;
	const minutes = Math.ceil(seconds / 60);
	if (minutes < 60) return `${minutes} min`;
	const rest = minutes % 60;
	return rest === 0 ? `${minutes / 60} h` : `${Math.floor(minutes / 60)} h ${rest} min`;
}
