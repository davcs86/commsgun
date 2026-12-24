import { SENTENCES, saveFailure, type SaveFailure } from '@hom3lab/tenant-kit-ui';
import type { ActionResult } from '$app/forms';
import { PROBE_DESTINATION_MAX, PROBE_KEY, PROVIDER_NAME } from './constants.js';
import { CHANNELS, type Channel } from './types.js';

/** The probe form's title: the sheet's and the page's. */
export const PROBE_TITLE = 'Send probe';

export type ProbeInput = {
	channel: Channel;
	to: string;
	provider: string | null;
	key: string;
	/** An earlier try of this very probe had no answer. */
	lost: boolean;
};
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
	return {
		channel: channel as Channel,
		to: to.trim(),
		provider: provider || null,
		key,
		// The destination of the probe that had none, which an edit without JavaScript leaves as it was.
		lost: get('lost') === to.trim()
	};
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
 * A send that brought back no result of the action's own. A gateway that fails does not know whether the message left,
 * whatever status it gives. `online` is `navigator.onLine` as Send was pressed.
 */
export function failedProbe(res: ActionResult, online: boolean): ProbeResult {
	const outcome = saveFailure(res, online)?.outcome;
	switch (outcome) {
		case 'offline':
			return { kind: 'offline' };
		case 'signed-out':
			return { kind: 'signed_out' };
		case 'someone-else':
			return { kind: 'someone_else' };
	}
	// The status of an answer that is not the app's is in its error alone.
	const status = res.status ?? (res.type === 'error' ? res.error.status : 0);
	return { kind: outcome === 'no-answer' || status >= 500 ? 'no_answer' : 'error' };
}

/** The lead of a probe that was not sent: the kit's own says that something was not saved. */
const NOT_SENT = "Couldn't send.";

/**
 * What is told of a probe that was not sent; null when it was. `lost`: a try before this one had no answer, so nothing
 * here may say that the probe was not sent.
 */
export function probeFailure(r: ProbeResult, app: string, lost: boolean): SaveFailure | null {
	const notSent = (outcome: SaveFailure['outcome'], sentence: string): SaveFailure => ({
		outcome,
		title: lost ? "Couldn't send again." : NOT_SENT,
		sentence: lost ? `${sentence} It may have been sent the first time.` : sentence
	});
	const soNotSent = lost ? '' : ", so this wasn't sent";
	const serverError = () =>
		notSent(
			'server-error',
			`Something went wrong on our side${lost ? '' : " and this wasn't sent"}. Try again in a moment.`
		);
	switch (r.kind) {
		case 'queued':
			return null;
		case 'invalid':
			if (r.field === 'to') return notSent('conflict', SENTENCES.notAccepted);
			return r.field === 'from'
				? notSent('conflict', `App ${app} has no default sender configured.`)
				: serverError();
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
			return notSent('offline', `No connection${soNotSent}. Try again when you're back online.`);
		case 'no_answer':
			return {
				outcome: 'no-answer',
				title: 'No answer.',
				sentence: 'This may not be sent. Send again.'
			};
		case 'signed_out':
			return {
				...notSent('signed-out', `You've been signed out${soNotSent}. Sign in, then send again.`),
				offer: 'sign-in'
			};
		case 'someone_else':
			return { ...notSent('someone-else', SENTENCES.someoneElse), offer: 'reload' };
		default:
			return serverError();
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
