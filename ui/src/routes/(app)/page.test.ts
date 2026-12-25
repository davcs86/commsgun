import { render } from 'svelte/server';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { parseFilters } from '../../lib/filters.js';
import { elements, textOf, withoutComments } from '../../lib/testing/html.js';
import { fakeApi, fakeEvent, refuse } from '../../lib/testing/api.js';
import type { Section } from '../../lib/types.js';

// The overview with its API sections down (legacy overview.spec.ts's setScenario('normal', [...]) cases): a failed
// section is data the page renders (UI-03), never a thrown error page.
const at = vi.hoisted(() => ({
	page: { url: new URL('http://ui.test/?range=1h'), state: {}, form: null, status: 200 },
	api: undefined as unknown
}));
vi.mock('$app/state', () => ({ page: at.page }));
vi.mock('../../lib/server/api.js', () => ({ server: () => ({ api: at.api }) }));

const { load } = await import('./+page.server.js');
const { default: Page } = await import('./+page.svelte');

const down = { ok: false, reason: 'unavailable' } as const;
const forbidden = { ok: false, reason: 'forbidden' } as const;
const NOW = new Date('2026-11-13T11:00:20Z');
const OVERVIEW = {
	providers: [
		{
			channel: 'email',
			name: 'resend',
			minute: { used: '3', limit: '10' },
			day: { used: '47', limit: '100', resetsAt: '2026-11-14T00:00:00Z' },
			held: '0'
		}
	]
};

let errors: ReturnType<typeof vi.spyOn>;
beforeEach(() => {
	errors = vi.spyOn(console, 'error').mockImplementation(() => {});
});
afterEach(() => errors.mockRestore());

/** The overview's load over a fake API whose handlers answer the named methods. */
async function loaded(path: string, handlers: Parameters<typeof fakeApi>[0]) {
	const fake = fakeApi(handlers);
	at.api = fake.api;
	const data = (await load(fakeEvent(path, { permissions: ['probe:send'] }) as never)) as Record<
		string,
		unknown
	>;
	return { data, rpcs: fake.calls.map((c) => c.rpc).sort() };
}

function page(path: string, data: Record<string, unknown>) {
	at.page.url = new URL(path, 'http://ui.test');
	const props = { data: { user: { username: 'tester', roles: [] }, now: NOW, ...data } };
	return withoutComments(render(Page, { props } as never).body);
}

const count = (text: string, part: string) => text.split(part).length - 1;

describe('the overview load', () => {
	it('with only stats down, the provider usage and facets still load', async () => {
		const { data } = await loaded('/?range=1h', {
			GetStats: () => refuse('unavailable'),
			GetOverview: () => OVERVIEW,
			GetFacets: () => ({ apps: ['homelab'] })
		});
		expect(data.stats).toEqual(down);
		expect((data.overview as Section<unknown>).ok).toBe(true);
		expect(data.facets).toEqual({ ok: true, data: { apps: ['homelab'], errorTypes: [] } });
	});

	it('with every data endpoint down, it still answers, each section as unavailable', async () => {
		const timeout = () => {
			throw new TypeError('fetch failed');
		};
		const { data } = await loaded('/', {
			GetStats: () => refuse('unavailable'),
			GetOverview: timeout,
			GetFacets: () => refuse('unavailable')
		});
		expect([data.stats, data.overview, data.facets]).toEqual([down, down, down]);
	});

	it('answers with its own time, which the page shows as the age of the numbers', async () => {
		const before = Date.now();
		const { data } = await loaded('/', {});
		expect((data.now as Date).getTime()).toBeGreaterThanOrEqual(before);
		expect((data.filters as { to: Date }).to).toEqual(data.now);
	});

	it('does not fetch the probe options: they load with the probe form', async () => {
		const { rpcs, data } = await loaded('/', {});
		expect(rpcs).toEqual(['GetFacets', 'GetOverview', 'GetStats']);
		expect(data.canProbe).toBe(true);
	});
});

describe('the overview page', () => {
	const filters = (qs: string) => parseFilters(new URLSearchParams(qs), NOW);
	const facets = { ok: true, data: { apps: ['homelab'], errorTypes: ['timeout'] } } as const;
	const provider = {
		channel: 'email',
		name: 'resend',
		minute: { used: 3, limit: 10 },
		day: { used: 47, limit: 100, resetsAt: '2026-11-14T00:00:00.000Z' },
		pausedUntil: null as string | null,
		pauseReason: null as string | null,
		held: 0
	};
	const up = { ok: true, data: { providers: [provider] } };
	const tries = (body: string) => elements(body, 'a').filter((a) => a.class?.includes('underline'));

	it('says what range it shows and when the numbers were loaded', () => {
		const data = { stats: { ok: true, data: emptyStats() }, overview: up, facets, canProbe: true };
		const body = page('/?range=1h', { filters: filters('range=1h'), ...data });
		expect(textOf(body)).toContain('Send probe Last hour · updated 11:00');
		expect(elements(body, 'span')).toContainEqual(expect.objectContaining({ role: 'status' }));
		// Refresh is a link to the same address: it works without JavaScript.
		expect(elements(body, 'a')).toContainEqual(
			expect.objectContaining({ href: '/?range=1h', 'aria-label': 'Refresh' })
		);
	});

	it('with everything down says so once, with Try again, and gives no time of numbers it has not', () => {
		const body = page('/?range=1h', {
			filters: filters('range=1h'),
			stats: down,
			overview: down,
			facets: down,
			canProbe: true
		});
		const text = textOf(body);
		expect(text).toContain('Couldn’t load the overview. Try again in a moment. Try again');
		expect(count(text, 'Couldn’t load')).toBe(1);
		expect(tries(body)).toEqual([expect.objectContaining({ href: '/?range=1h' })]);
		expect(text).not.toContain('updated');
		expect(body).not.toContain('data-testid="stat-tiles"');
		expect(text).not.toContain('Provider usage');
	});

	it('to an account without the role says whom to ask, and offers nothing that would be refused', () => {
		const body = page('/', {
			filters: filters(''),
			stats: forbidden,
			overview: forbidden,
			facets: forbidden,
			canProbe: false
		});
		const text = textOf(body);
		expect(text).toBe(
			'Overview Your account can sign in but cannot read messages. Ask an administrator for access.'
		);
		expect(elements(body, 'form')).toEqual([]);
		expect(elements(body, 'a')).toEqual([]);
	});

	it('with facets down, the filters keep app and error type from the URL as text fields', () => {
		const body = page('/?range=1h&app=homelab&error_type=timeout', {
			filters: filters('range=1h&app=homelab&error_type=timeout'),
			stats: { ok: true, data: emptyStats() },
			overview: { ok: true, data: { providers: [] } },
			facets: down,
			canProbe: false
		});
		const text = textOf(body);
		expect(text).toContain(`Filters · 2 Message type`);
		const inputs = elements(body, 'input');
		// The Filters form's own text fields, not the Custom range form's hidden copies.
		const field = (name: string) => inputs.filter((i) => i.name === name && i.type !== 'hidden');
		expect(field('app')).toEqual([expect.objectContaining({ value: 'homelab' })]);
		expect(field('error_type')).toEqual([expect.objectContaining({ value: 'timeout' })]);
		expect(inputs).toContainEqual({ type: 'hidden', name: 'range', value: '1h' });
		expect(text).toContain('The list of apps couldn’t be loaded. Type the name.');
		expect(text).toContain(
			'The list of error types couldn’t be loaded. Type the code, such as timeout.'
		);
		// The page itself has loaded: no section is missing.
		expect(text).not.toContain('Couldn’t load');
	});

	it('an app and an error type of the address that no message has stay chosen in the filters', () => {
		const choices = (query: string) => {
			const stats = { ok: true, data: emptyStats() };
			const data = { filters: filters(query), stats, overview: up, facets, canProbe: false };
			return elements(page(`/?${query}`, data), 'option');
		};
		const chosen = (query: string) =>
			choices(query)
				.filter((o) => 'selected' in o)
				.map((o) => o.value);
		expect(chosen('range=1h&app=gone&error_type=old')).toEqual(['', 'gone', '', 'old']);
		expect(chosen('range=1h&app=homelab&error_type=timeout')).toEqual(['', 'homelab', '', 'timeout']);
		const all = choices('range=1h').length;
		expect(choices('range=1h&app=homelab&error_type=timeout')).toHaveLength(all);
		expect(choices('range=1h&app=gone&error_type=old')).toHaveLength(all + 2);
	});

	it('with one section down names it, and the other still renders', () => {
		const base = { filters: filters('range=1h'), facets, canProbe: true };
		const noStats = page('/?range=1h', { ...base, stats: down, overview: up });
		expect(textOf(noStats)).toContain('Couldn’t load the totals. Try again in a moment.');
		expect(count(textOf(noStats), 'Couldn’t load')).toBe(1);
		expect(textOf(noStats)).toContain('Provider usage Email resend 47 / 100 today');
		expect(noStats).not.toContain('data-testid="stat-tiles"');

		const stats = { ok: true, data: emptyStats() };
		const noUsage = page('/?range=1h', { ...base, stats, overview: down });
		expect(textOf(noUsage)).toContain('Couldn’t load the provider usage. Try again in a moment.');
		expect(count(textOf(noUsage), 'Couldn’t load')).toBe(1);
		expect(noUsage).toContain('data-testid="stat-tiles"');
	});

	it('a paused provider stands above the controls and the numbers', () => {
		const paused = { ...provider, pausedUntil: '2026-11-13T11:30:00Z', pauseReason: 'daily_quota' };
		const body = page('/', {
			filters: filters(''),
			stats: { ok: true, data: emptyStats() },
			overview: { ok: true, data: { providers: [paused] } },
			facets,
			canProbe: true
		});
		const at = body.indexOf('data-testid="paused"');
		expect(at).toBeGreaterThan(0);
		expect(at).toBeLessThan(body.indexOf('aria-label="Range"'));
		expect(at).toBeLessThan(body.indexOf('data-testid="stat-tiles"'));
	});

	it('an app leads to the messages its number counts: the same filters, in the hours that were counted', () => {
		const stats = {
			...emptyStats(),
			from: '2026-11-13T10:01:00.000Z',
			to: '2026-11-13T11:01:00.000Z',
			byApp: [{ key: 'homelab', count: 3 }]
		};
		const data = { stats: { ok: true, data: stats }, overview: up, facets, canProbe: true };
		const hrefs = (qs: string) =>
			elements(page(`/?${qs}`, { filters: filters(qs), ...data }), 'a')
				.map((a) => a.href.replaceAll('&amp;', '&'))
				.filter((h) => h.includes('app=homelab'));
		expect(hrefs('range=1h&channel=email')).toEqual([
			'/messages?from=2026-11-13T10%3A01%3A00.000Z&to=2026-11-13T11%3A01%3A00.000Z&channel=email&app=homelab'
		]);
		// The list finds earlier errors too, so its rows would not be the ones counted.
		expect(hrefs('range=1h&error_type=timeout')).toEqual([]);
	});
});

function emptyStats() {
	const zero = {
		enqueued: 0,
		sent: 0,
		delivered: 0,
		bounced: 0,
		complained: 0,
		failed: 0,
		expired: 0,
		retries: 0
	};
	return {
		from: '2026-11-13T10:00:00Z',
		to: '2026-11-13T11:00:00Z',
		bucketSeconds: 60,
		totals: { ...zero, queuedNow: 0 },
		series: [],
		byErrorType: [],
		byApp: []
	};
}
