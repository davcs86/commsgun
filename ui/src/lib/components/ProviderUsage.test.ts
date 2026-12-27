import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import { providerStatus as email } from '../testing/fixtures.js';
import { textOf, withoutComments } from '../testing/html.js';
import type { ProviderStatus } from '../types.js';
import ProviderUsage from './ProviderUsage.svelte';

// The pauses the run's fake provider never reaches (legacy overview.spec.ts's hostile, auth, window and mixed stubs).
const RESUMES = '2026-11-14T00:00:00.000Z';
const MONTH_END = '2026-12-01T00:00:00.000Z';
const html = (providers: ProviderStatus[]) =>
	withoutComments(render(ProviderUsage, { props: { providers } }).body);
const bars = (body: string) => body.split('<progress').length - 1;

describe('ProviderUsage', () => {
	it('shows the day quota as a bar, the minute window, the reset time and a channel without a provider', () => {
		const none = email({ channel: 'sms', id: '', name: null, label: '', enabled: false, held: 2 });
		const body = html([email(), none]);
		const text = textOf(body);
		expect(text).toContain('Email Resend 47 / 100 today');
		expect(text).toContain('3 / 10 this minute');
		expect(text).toContain(`resets`);
		expect(body).toContain(`datetime="${RESUMES}"`);
		expect(body).toContain('aria-label="Resend daily usage"');
		expect(body).toContain('max="100"');
		expect(text).toContain('SMS No provider · 2 held');
		expect(text).not.toContain('resumes');
	});

	it('shows a month limit as a bar of its own, and a month without one as a count', () => {
		expect(textOf(html([email()]))).toMatch(/412 this month 3 \/ 10 this minute$/);
		const month = { used: 480, limit: 500, resetsAt: MONTH_END };
		const body = html([email({ day: { used: 12, limit: 0, resetsAt: RESUMES }, month })]);
		expect(textOf(body)).toMatch(/^Provider usage Email Resend 12 today 480 \/ 500 this month resets /);
		expect(body).toContain('aria-label="Resend monthly usage"');
		expect(body).toContain(`datetime="${MONTH_END}"`);
		expect(bars(body)).toBe(1);
	});

	it('shows each provider of a channel by its name, and one that is disabled as that', () => {
		const pause = { pauseReason: 'window_day', pausedUntil: RESUMES };
		const second = email({ id: 'mailgun-1', name: 'mailgun', label: 'Mailgun EU', enabled: false });
		const text = textOf(html([email(), { ...second, ...pause }]));
		expect(text).toContain('Email Resend 47 / 100 today');
		expect(text).toContain('Email Mailgun EU 47 / 100 today');
		expect(text).toMatch(/Disabled$/);
		expect(text).not.toContain('Daily limit');
	});

	it.each([
		['daily_quota', /Daily quota reached · resumes (\d{1,2} \w{3}( \d{4})?, )?\d{2}:\d{2}$/],
		['window_day', /Daily limit reached · resumes /],
		['window_month', /Monthly limit reached · resumes /],
		['monthly_quota', /Monthly quota reached · tries again /],
		['rate_limit', /Rate limited · tries again /],
		['auth', /Provider rejected the API key · tries again /],
		['account', /Provider rejected the account or its domain · tries again /]
	])('a provider paused by %s says so, and what happens then', (pauseReason, told) => {
		expect(textOf(html([email({ pauseReason, pausedUntil: RESUMES })]))).toMatch(told);
	});

	it('a provider whose stored key cannot be read says so, and promises no time', () => {
		expect(textOf(html([email({ pauseReason: 'credential' })]))).toMatch(
			/Its stored key can’t be read$/
		);
	});
});
