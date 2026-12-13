import { PROBE_DESTINATION_MAX, PROBE_KEY, PROVIDER_NAME } from './constants.js';
import { CHANNELS, type Channel } from './types.js';

export type ProbeInput = { channel: Channel; to: string; provider: string | null; key: string };
export type ProbeResult =
	| { kind: 'queued'; messageId: string; held: boolean }
	| { kind: 'invalid'; field: 'to' | 'from' | 'other' }
	| { kind: 'rate_limited'; window: 'minute' | 'day'; retryAfterSeconds: number }
	| { kind: 'stale' }
	| { kind: 'unavailable' }
	| { kind: 'error' };

/** A refused SendProbe: the HTTP status toHttpError gives its code, and refusalOf's name and details. */
export type ProbeRefusal = {
	status: number;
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
	const key = get('key');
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

// Rounds up, so the wait shown is never shorter than the real one.
export function formatWait(seconds: number): string {
	if (seconds < 60) return `${Math.max(1, Math.ceil(seconds))} s`;
	const minutes = Math.ceil(seconds / 60);
	if (minutes < 60) return `${minutes} min`;
	const rest = minutes % 60;
	return rest === 0 ? `${minutes / 60} h` : `${Math.floor(minutes / 60)} h ${rest} min`;
}
