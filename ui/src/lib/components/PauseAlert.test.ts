import { render } from 'svelte/server';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { providerStatus as provider } from '../testing/fixtures.js';
import { elements, textOf, withoutComments } from '../testing/html.js';
import type { ProviderStatus } from '../types.js';
import PauseAlert from './PauseAlert.svelte';

const MIDNIGHT = '2026-12-24T00:00:00.000Z';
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
			'window_month',
			'2027-01-01T00:00:00.000Z',
			'Email is paused: monthly limit reached. Sending resumes 1 Jan 2027, 00:00.'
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
		],
		[
			'account',
			'2026-12-23T09:24:00.000Z',
			'Email is paused: the provider refused the account or its domain. Check both at the provider.'
		],
		[
			'credential',
			null,
			'Email is paused: its stored key can’t be read. Enter the key again.'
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
				provider({ channel: 'sms', id: 'twilio', label: 'Twilio', pauseReason: 'daily_quota', pausedUntil: MIDNIGHT })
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

	it('says nothing for a channel without a provider, or a disabled one: settings, not events', () => {
		expect(html(provider({ name: null, enabled: false, held: 3 })).trim()).toBe('');
		expect(html(provider({ enabled: false, pauseReason: 'auth' })).trim()).toBe('');
	});

	describe('with several providers on the channel', () => {
		const mailgun = (over: Parameters<typeof provider>[0]) =>
			provider({ id: 'mailgun-1', name: 'mailgun', label: 'Mailgun EU', ...over });
		const atLimit = { pauseReason: 'window_day', pausedUntil: MIDNIGHT };

		it('says nothing of a limit that one has reached while another sends', () => {
			expect(html(provider(atLimit), mailgun({})).trim()).toBe('');
			expect(html(provider(atLimit), mailgun({ pauseReason: 'rate_limit' })).trim()).toBe('');
		});

		it('names the one that needs somebody, and does not call the channel paused', () => {
			expect(said(html(provider(atLimit), mailgun({ pauseReason: 'auth' }), provider({ id: 'r2' })))).toBe(
				'Mailgun EU is paused: the provider refused the API key. Check the key.'
			);
		});

		it('says that the channel is paused once none can send, and why for each', () => {
			const body = html(provider(atLimit), mailgun({ pauseReason: 'auth' }));
			expect(said(body)).toBe(
				'Email is paused: no provider can send. Resend: daily limit reached. Sending resumes 24 Dec, 00:00. ' +
					'Mailgun EU: the provider refused the API key. Check the key.'
			);
			expect(body.split('data-testid="paused"').length - 1).toBe(1);
		});

		it('counts only the enabled ones', () => {
			expect(said(html(provider(atLimit), mailgun({ enabled: false })))).toBe(
				'Email is paused: daily limit reached. Sending resumes 24 Dec, 00:00.'
			);
		});
	});
});
