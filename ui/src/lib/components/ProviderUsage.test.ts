import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import { textOf, withoutComments } from '../testing/html.js';
import type { ProviderStatus } from '../types.js';
import ProviderUsage from './ProviderUsage.svelte';

// The pauses the run's fake provider never reaches (legacy overview.spec.ts's hostile, auth, window and mixed stubs).
const RESUMES = '2026-11-14T00:00:00.000Z';
const email = (over: Partial<ProviderStatus>): ProviderStatus => ({
	channel: 'email',
	name: 'resend',
	minute: { used: 3, limit: 10 },
	day: { used: 47, limit: 100, resetsAt: '2026-11-14T00:00:00.000Z' },
	pausedUntil: null,
	pauseReason: null,
	held: 0,
	...over
});
const html = (providers: ProviderStatus[]) =>
	withoutComments(render(ProviderUsage, { props: { providers } }).body);

describe('ProviderUsage', () => {
	it('shows the day quota as a bar, the minute window, the reset time and a channel without a provider', () => {
		const body = html([email({}), { ...email({ held: 2 }), channel: 'sms', name: null }]);
		const text = textOf(body);
		expect(text).toContain('Email resend 47 / 100 today');
		expect(text).toContain('3 / 10 this minute');
		expect(text).toContain(`resets`);
		expect(body).toContain(`datetime="${RESUMES}"`);
		expect(body).toContain('aria-label="resend daily usage"');
		expect(body).toContain('max="100"');
		expect(text).toContain('SMS No provider · 2 held');
		expect(text).not.toContain('resumes');
	});

	it('a provider paused at its quota says so and when it resumes', () => {
		const text = textOf(
			html([
				email({
					day: { used: 100, limit: 100, resetsAt: RESUMES },
					pauseReason: 'daily_quota',
					pausedUntil: RESUMES
				})
			])
		);
		expect(text).toContain('100 / 100 today');
		expect(text).toMatch(/Daily quota reached · resumes (\d{1,2} \w{3}( \d{4})?, )?\d{2}:\d{2}$/);
	});

	it('a provider paused for a rejected API key says so', () => {
		const text = textOf(html([email({ pauseReason: 'auth', pausedUntil: RESUMES })]));
		expect(text).toMatch(/Provider rejected the API key · tries again /);
		expect(text).not.toContain('resumes');
	});

	it('a provider at its own daily limit shows the local limit, not a quota', () => {
		const text = textOf(html([email({ pauseReason: 'window_day', pausedUntil: RESUMES })]));
		expect(text).toMatch(/Daily limit reached · resumes /);
		expect(text).not.toContain('window_day');
		expect(text).not.toContain('quota');
	});

	it('mixed: a monthly quota with held messages, and a rate-limited provider without a day limit', () => {
		const body = html([
			email({ pauseReason: 'monthly_quota', pausedUntil: RESUMES, held: 4 }),
			{
				...email({ pauseReason: 'rate_limit', pausedUntil: RESUMES }),
				channel: 'sms',
				name: 'fake-sms',
				day: { used: 12, limit: 0, resetsAt: RESUMES }
			}
		]);
		const text = textOf(body);
		expect(text).toMatch(/Monthly quota reached · tries again /);
		expect(text).not.toContain('resumes');
		expect(text).toContain('4 held');
		expect(text).toMatch(/SMS fake-sms 12 today .*Rate limited · tries again /);
		expect(body.split('<progress').length - 1).toBe(1);
	});
});
