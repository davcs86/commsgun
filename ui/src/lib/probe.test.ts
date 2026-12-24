import { SENTENCES } from '@hom3lab/tenant-kit-ui';
import type { ActionResult } from '$app/forms';
import { describe, expect, it } from 'vitest';
import {
	failedProbe,
	formatWait,
	parseProbeInput,
	probeFailure,
	refusedProbe,
	validDestination,
	type ProbeResult
} from './probe.js';

const KEY = '3f2b8c1e-5d4a-4e6f-9a1b-0c2d3e4f5a6b';

describe('validDestination', () => {
	it('accepts one bare email address', () => {
		expect(validDestination('email', 'me@example.com')).toBe(true);
		expect(validDestination('email', 'first.last+tag@sub.example.co')).toBe(true);
	});

	it.each([
		'',
		'no-at',
		'Me <me@example.com>',
		'a@b.io\r\nBcc: x@y.io',
		'a@b.io, c@d.io',
		'a b@c.io',
		'<script>alert(1)</script>',
		`${'a'.repeat(400)}@example.com`
	])('rejects the email destination %j', (to) => {
		expect(validDestination('email', to)).toBe(false);
	});

	it('accepts an E.164 number only', () => {
		expect(validDestination('sms', '+15551234567')).toBe(true);
		for (const to of ['5551234567', '+0123', '+1555 123 4567', '+1', '+1234567890123456', ''])
			expect(validDestination('sms', to)).toBe(false);
		expect(validDestination('sms', 'me@example.com')).toBe(false);
	});
});

describe('parseProbeInput', () => {
	const form = (fields: Record<string, string | undefined>) => {
		const f = new FormData();
		for (const [k, v] of Object.entries(fields)) if (v !== undefined) f.set(k, v);
		return f;
	};
	const ok = {
		channel: 'email',
		to: ' me@example.com ',
		provider_email: 'resend',
		provider_sms: '',
		'idempotency-key': KEY
	};

	it("returns the input with the destination trimmed and the chosen channel's provider", () => {
		expect(parseProbeInput(form(ok))).toEqual({
			channel: 'email',
			to: 'me@example.com',
			provider: 'resend',
			key: KEY,
			lost: false
		});
		expect(parseProbeInput(form({ ...ok, channel: 'sms' }))?.provider).toBeNull();
	});

	it('knows that a try before had no answer, unless the probe is another one by now', () => {
		expect(parseProbeInput(form({ ...ok, lost: 'me@example.com' }))?.lost).toBe(true);
		expect(parseProbeInput(form({ ...ok, lost: 'you@example.com' }))?.lost).toBe(false);
	});

	it.each([
		{ ...ok, channel: 'fax' },
		{ ...ok, to: undefined },
		{ ...ok, provider_email: undefined },
		{ ...ok, provider_email: 'Re send' },
		{ ...ok, 'idempotency-key': '' },
		{ ...ok, 'idempotency-key': 'a b' },
		{ ...ok, 'idempotency-key': 'k'.repeat(65) },
		{ ...ok, 'idempotency-key': undefined }
	])('returns null for %j', (fields) => {
		expect(parseProbeInput(form(fields))).toBeNull();
	});
});

describe('refusedProbe', () => {
	it('names the refused field: the destination, the sender, or another', () => {
		expect(refusedProbe({ status: 400, name: 'invalid_recipient', field: 'to' })).toEqual({
			kind: 'invalid',
			field: 'to'
		});
		expect(refusedProbe({ status: 400, name: 'sender_required', field: 'from' })).toEqual({
			kind: 'invalid',
			field: 'from'
		});
		expect(refusedProbe({ status: 400, name: 'idempotency_key_required' })).toEqual({
			kind: 'invalid',
			field: 'other'
		});
	});

	it('says which limit was reached and when to retry', () => {
		expect(
			refusedProbe({ status: 429, name: 'rate_limited', quota: 'day', retryAfterSeconds: 3600 })
		).toEqual({ kind: 'rate_limited', window: 'day', retryAfterSeconds: 3600 });
		expect(
			refusedProbe({ status: 429, name: 'rate_limited', quota: 'minute', retryAfterSeconds: 42 })
		).toEqual({ kind: 'rate_limited', window: 'minute', retryAfterSeconds: 42 });
		expect(refusedProbe({ status: 429, name: 'rate_limited' })).toEqual({
			kind: 'rate_limited',
			window: 'minute',
			retryAfterSeconds: 1
		});
	});

	it('reloads the options when they changed: a mismatch, a missing app or a refused channel', () => {
		for (const r of [
			{ status: 409, name: 'provider_mismatch' },
			{ status: 409, name: 'probe_app_missing' },
			{ status: 403, name: 'channel_not_allowed' }
		])
			expect(refusedProbe(r)).toEqual({ kind: 'stale' });
	});

	it('is unavailable for a 503 and an error for anything else', () => {
		expect(refusedProbe({ status: 503, name: 'unavailable', retryAfterSeconds: 1 })).toEqual({
			kind: 'unavailable'
		});
		expect(refusedProbe({ status: 409, name: 'idempotency_conflict' })).toEqual({ kind: 'error' });
		expect(refusedProbe({ status: 500, name: 'internal' })).toEqual({ kind: 'error' });
	});

	it('is no answer when the API may have taken it, whatever status the failure has', () => {
		for (const status of [500, 503])
			expect(refusedProbe({ status, unanswered: true })).toEqual({ kind: 'no_answer' });
	});
});

describe('failedProbe', () => {
	/** What SvelteKit makes of an answer that is not the action's: the status is in the error alone. */
	const strange = (status: number, message = 'x') =>
		({ type: 'error', error: { status, message } }) as ActionResult;
	/** A request that failed in the browser. */
	const none = strange(500);

	it('tells no connection, no answer and an answer that is a failure apart', () => {
		expect(failedProbe(none, false)).toEqual({ kind: 'offline' });
		expect(failedProbe(none, true)).toEqual({ kind: 'no_answer' });
		expect(failedProbe(strange(413), true)).toEqual({ kind: 'error' });
	});

	it.each([500, 502, 503, 504])(
		"takes a gateway's %i as no answer: it does not know whether the message left",
		(status) => {
			expect(failedProbe(strange(status), true)).toEqual({ kind: 'no_answer' });
			expect(failedProbe({ ...strange(status), status } as ActionResult, true)).toEqual({
				kind: 'no_answer'
			});
		}
	);

	it('knows an ended session and somebody else in it: nothing was sent', () => {
		expect(failedProbe(strange(401), true)).toEqual({ kind: 'signed_out' });
		const elsewhere = { ...strange(409, SENTENCES.someoneElse), status: 409 } as ActionResult;
		expect(failedProbe(elsewhere, true)).toEqual({ kind: 'someone_else' });
	});
});

describe('probeFailure', () => {
	const NOT_SENT = "Couldn't send.";
	const SERVER = "Something went wrong on our side and this wasn't sent. Try again in a moment.";
	it.each<[ProbeResult, string, string]>([
		[
			{ kind: 'rate_limited', window: 'minute', retryAfterSeconds: 42 },
			NOT_SENT,
			'The ops per-minute limit is reached. Try again in 42 s.'
		],
		[
			{ kind: 'rate_limited', window: 'day', retryAfterSeconds: 3600 },
			NOT_SENT,
			'The ops daily limit is reached. Try again in 1 h.'
		],
		[
			{ kind: 'stale' },
			NOT_SENT,
			'The configuration changed. Options were reloaded; check them and send again.'
		],
		[{ kind: 'invalid', field: 'from' }, NOT_SENT, 'App ops has no default sender configured.'],
		[{ kind: 'invalid', field: 'other' }, NOT_SENT, SERVER],
		[{ kind: 'unavailable' }, NOT_SENT, SERVER],
		[{ kind: 'error' }, NOT_SENT, SERVER],
		[
			{ kind: 'offline' },
			NOT_SENT,
			"No connection, so this wasn't sent. Try again when you're back online."
		],
		[{ kind: 'no_answer' }, 'No answer.', 'This may not be sent. Send again.']
	])('%j', (result, title, sentence) => {
		expect(probeFailure(result, 'ops', false)).toEqual({
			outcome: expect.any(String),
			title,
			sentence
		});
	});

	it.each<[ProbeResult, string]>([
		[
			{ kind: 'rate_limited', window: 'minute', retryAfterSeconds: 42 },
			'The ops per-minute limit is reached. Try again in 42 s.'
		],
		[
			{ kind: 'stale' },
			'The configuration changed. Options were reloaded; check them and send again.'
		],
		[{ kind: 'invalid', field: 'from' }, 'App ops has no default sender configured.'],
		[{ kind: 'unavailable' }, 'Something went wrong on our side. Try again in a moment.'],
		[{ kind: 'error' }, 'Something went wrong on our side. Try again in a moment.'],
		[{ kind: 'offline' }, "No connection. Try again when you're back online."],
		[{ kind: 'signed_out' }, "You've been signed out. Sign in, then send again."],
		[{ kind: 'someone_else' }, 'Someone else is signed in on this device.']
	])('after a try without an answer never says that it was not sent: %j', (result, reason) => {
		const first = probeFailure(result, 'ops', false);
		expect(probeFailure(result, 'ops', true)).toEqual({
			...first,
			title: "Couldn't send again.",
			sentence: `${reason} It may have been sent the first time.`
		});
	});

	it('says of a second try without an answer what it says of the first', () => {
		const again = probeFailure({ kind: 'no_answer' }, 'ops', true);
		expect(again).toEqual(probeFailure({ kind: 'no_answer' }, 'ops', false));
	});

	it('offers the way back in to an ended session, and a reload once somebody else has signed in', () => {
		expect(probeFailure({ kind: 'signed_out' }, 'ops', false)).toEqual({
			outcome: 'signed-out',
			title: NOT_SENT,
			sentence: "You've been signed out, so this wasn't sent. Sign in, then send again.",
			offer: 'sign-in'
		});
		expect(probeFailure({ kind: 'someone_else' }, 'ops', false)).toEqual({
			outcome: 'someone-else',
			title: NOT_SENT,
			sentence: 'Someone else is signed in on this device.',
			offer: 'reload'
		});
	});

	it('is nothing for a probe that was sent alone', () => {
		expect(probeFailure({ kind: 'queued', messageId: 'm', held: false }, 'ops', false)).toBeNull();
		// What a toast says of a refused destination, whose field is gone.
		expect(probeFailure({ kind: 'invalid', field: 'to' }, 'ops', false)).toMatchObject({
			title: NOT_SENT,
			sentence: SENTENCES.notAccepted
		});
	});
});

describe('formatWait', () => {
	it.each([
		[0, '1 s'],
		[42, '42 s'],
		[59.2, '60 s'],
		[60, '1 min'],
		[61, '2 min'],
		[3600, '1 h'],
		[3601, '1 h 1 min'],
		[43_200, '12 h']
	])('formatWait(%d) is %j', (seconds, want) => {
		expect(formatWait(seconds)).toBe(want);
	});
});
