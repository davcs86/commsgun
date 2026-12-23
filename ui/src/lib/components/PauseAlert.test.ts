import { render } from 'svelte/server';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { elements, textOf, withoutComments } from '../testing/html.js';
import type { ProviderStatus } from '../types.js';
import PauseAlert from './PauseAlert.svelte';

const MIDNIGHT = '2026-12-24T00:00:00.000Z';
const provider = (over: Partial<ProviderStatus>): ProviderStatus => ({
	channel: 'email',
	name: 'resend',
	minute: { used: 3, limit: 10 },
	day: { used: 47, limit: 100, resetsAt: MIDNIGHT },
	pausedUntil: null,
	pauseReason: null,
	held: 0,
	...over
});
// textOf puts a space where a tag ends, also before a full stop.
const said = (body: string) => textOf(body).replaceAll(' .', '.');
const html = (...providers: ProviderStatus[]) =>
	withoutComments(render(PauseAlert, { props: { providers } }).body);

beforeEach(() => {
	vi.useFakeTimers({ now: new Date('2026-12-23T08:38:00Z'), toFake: ['Date'] });
});
afterEach(() => vi.useRealTimers());

describe('PauseAlert', () => {
	it.each([
		[
			'daily_quota',
			MIDNIGHT,
			'Email is paused: daily quota reached. Sending resumes 24 Dec, 00:00.'
		],
		[
			'window_day',
			MIDNIGHT,
			'Email is paused: daily limit reached. Sending resumes 24 Dec, 00:00.'
		],
		[
			'monthly_quota',
			'2026-12-23T09:24:00.000Z',
			'Email is paused: monthly quota reached. commsgun tries again at 09:24.'
		],
		[
			'monthly_quota',
			'2026-12-24T02:24:00.000Z',
			'Email is paused: monthly quota reached. commsgun tries again 24 Dec, 02:24.'
		],
		[
			'auth',
			'2026-12-23T09:24:00.000Z',
			'Email is paused: the provider refused the API key. Check the key.'
		]
	])('%s until %s', (pauseReason, pausedUntil, text) => {
		const body = html(provider({ pauseReason, pausedUntil }));
		expect(said(body)).toBe(text);
		expect(elements(body, 'div')[0]).toMatchObject({ role: 'alert' });
	});

	it('promises no time when the API gave none', () => {
		expect(textOf(html(provider({ pauseReason: 'daily_quota' })))).toBe(
			'Email is paused: daily quota reached.'
		);
	});

	it('names each channel that is paused', () => {
		const text = textOf(
			html(
				provider({ pauseReason: 'auth' }),
				provider({ channel: 'sms', name: 'twilio', pauseReason: 'daily_quota', pausedUntil: MIDNIGHT })
			)
		);
		expect(text).toContain('Email is paused: the provider refused the API key.');
		expect(text).toContain('SMS is paused: daily quota reached.');
	});

	it.each(['window_minute', 'rate_limit', null])(
		'says nothing for %s, which comes and goes by itself',
		(pauseReason) => {
			expect(html(provider({ pauseReason, pausedUntil: MIDNIGHT })).trim()).toBe('');
		}
	);

	it('says nothing for a channel without a provider: a setting, not an event', () => {
		expect(html(provider({ name: null, held: 3 })).trim()).toBe('');
	});
});
