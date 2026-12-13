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
const NOT_RESPONDING = 'The delivery API is not responding';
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
	const props = { data: { user: { username: 'tester', roles: [] }, ...data } };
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

	it('does not fetch the probe options: they load with the probe form', async () => {
		const { rpcs, data } = await loaded('/', {});
		expect(rpcs).toEqual(['GetFacets', 'GetOverview', 'GetStats']);
		expect(data.canProbe).toBe(true);
	});
});

describe('the overview page', () => {
	const filters = (qs: string) => parseFilters(new URLSearchParams(qs), new Date());

	it('with its data endpoints down, each section says the API is not responding, with Retry', () => {
		const body = page('/?range=1h', {
			filters: filters('range=1h'),
			stats: down,
			overview: down,
			facets: down,
			canProbe: true
		});
		const text = textOf(body);
		expect(text).toContain('Overview Signed in as tester');
		// Stats and provider usage, and the filters' own notice that the choices could not load.
		expect(count(text, NOT_RESPONDING)).toBe(3);
		expect(count(text, 'Retry')).toBe(2);
		expect(body).not.toContain('data-testid="stat-tiles"');
		expect(text).not.toContain('Provider usage');
	});

	it('with facets down, the filters keep app and error type from the URL as text fields', () => {
		const body = page('/?range=1h&app=homelab&error_type=timeout', {
			filters: filters('range=1h&app=homelab&error_type=timeout'),
			stats: { ok: true, data: emptyStats() },
			overview: { ok: true, data: { providers: [] } },
			facets: down,
			canProbe: false
		});
		expect(textOf(body)).toContain(`Filters · 2 Message type`);
		const inputs = elements(body, 'input');
		// The Filters form's own text fields, not the Custom range form's hidden copies.
		const field = (name: string) => inputs.filter((i) => i.name === name && i.type !== 'hidden');
		expect(field('app')).toEqual([expect.objectContaining({ value: 'homelab' })]);
		expect(field('error_type')).toEqual([expect.objectContaining({ value: 'timeout' })]);
		expect(inputs).toContainEqual({ type: 'hidden', name: 'range', value: '1h' });
		expect(count(textOf(body), NOT_RESPONDING)).toBe(1);
	});

	it('with only stats down, provider usage still renders', () => {
		const body = page('/?range=1h', {
			filters: filters('range=1h'),
			stats: down,
			overview: {
				ok: true,
				data: {
					providers: [
						{
							channel: 'email',
							name: 'resend',
							minute: { used: 3, limit: 10 },
							day: { used: 47, limit: 100, resetsAt: '2026-11-14T00:00:00.000Z' },
							pausedUntil: null,
							pauseReason: null,
							held: 0
						}
					]
				}
			},
			facets: { ok: true, data: { apps: [], errorTypes: [] } },
			canProbe: true
		});
		const text = textOf(body);
		expect(count(text, NOT_RESPONDING)).toBe(1);
		expect(text).toContain('Provider usage Email resend 47 / 100 today');
		expect(body).not.toContain('data-testid="stat-tiles"');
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
