import { render } from 'svelte/server';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { fakeApi, fakeEvent, refuse } from '../../../lib/testing/api.js';
import { elements, textOf } from '../../../lib/testing/html.js';
import type { ProbeResult } from '../../../lib/probe.js';

// The probe with app ops missing, the API down and the answers the e2e run cannot reach (legacy probe.spec.ts's
// setScenario('down') and setProbeMode cases).
const at = vi.hoisted(() => ({ api: undefined as unknown }));
vi.mock('../../../lib/server/api.js', () => ({ server: () => ({ api: at.api }) }));

const { load, actions } = await import('./+page.server.js');
const { default: Page } = await import('./+page.svelte');

const OPS = {
	ok: true,
	data: {
		app: 'ops',
		available: true,
		channels: [{ channel: 'email', enabled: true, provider: 'fake', sender: 'probe@commsgun.test' }]
	}
};
const page = (options: unknown, form: unknown = null) =>
	render(Page, { props: { data: { key: 'k', options }, form } as never }).body;
const answered = (result: ProbeResult) =>
	textOf(page(OPS, { values: { channel: 'email', to: 'me@example.com' }, key: 'k', result }));

let errors: ReturnType<typeof vi.spyOn>;
beforeEach(() => {
	errors = vi.spyOn(console, 'error').mockImplementation(() => {});
});
afterEach(() => errors.mockRestore());

describe('the probe page', () => {
	it('without app ops explains and offers no Send', () => {
		const body = page({ ok: true, data: { app: 'ops', available: false, channels: [] } });
		expect(textOf(body)).toContain('App ops is not configured, so probes cannot be sent.');
		expect(body).not.toContain('action="/probe"');
	});

	it('with app ops offers the form', () => {
		const body = page(OPS);
		expect(textOf(body)).not.toContain('is not configured');
		expect(body).toContain('action="/probe"');
	});

	it('with the probes down says the API is not responding, with Retry, and offers no form', () => {
		const body = page({ ok: false, reason: 'unavailable' });
		expect(textOf(body)).toContain('The delivery API is not responding Retry');
		expect(elements(body, 'a')).toContainEqual(expect.objectContaining({ href: '/probe' }));
		expect(body).not.toContain('action="/probe"');
	});

	it('a send the API did not answer says so, and the form stays to send again', () => {
		const text = answered({ kind: 'unavailable' });
		expect(text).toContain('The API is unavailable. Try again.');
		expect(text).toContain('Send');
	});

	it('an app without a default sender is reported', () => {
		expect(answered({ kind: 'invalid', field: 'from' })).toContain(
			'App ops has no default sender configured.'
		);
	});
});

describe('the probe server', () => {
	it('loads the options as unavailable while the API is down, and again once it is back', async () => {
		at.api = fakeApi({ ListProbes: () => refuse('unavailable') }).api;
		const down = (await load(fakeEvent('/probe') as never)) as Record<string, unknown>;
		expect(down.options).toEqual({ ok: false, reason: 'unavailable' });
		at.api = fakeApi({ ListProbes: () => ({ app: 'ops', available: true, channels: [] }) }).api;
		const back = (await load(fakeEvent('/probe') as never)) as Record<string, unknown>;
		expect(back.options).toMatchObject({ ok: true, data: { app: 'ops', available: true } });
	});

	it('a send the network failed is unavailable and keeps its key, so sending again is the same probe', async () => {
		const key = '3f2b8c1e-5d4a-4e6f-9a1b-0c2d3e4f5a6b';
		const form = { channel: 'email', to: 'me@example.com', key, provider_email: 'fake' };
		let up = false;
		const fake = fakeApi({
			SendProbe: () => {
				if (!up) throw new TypeError('fetch failed');
				return { requestId: 'r1', messageIds: ['m-1'], held: false };
			}
		});
		at.api = fake.api;
		const failed = await actions.default(fakeEvent('/probe', { form }) as never);
		expect(failed).toMatchObject({ status: 503, data: { key, result: { kind: 'unavailable' } } });

		up = true;
		const sent = await actions.default(fakeEvent('/probe', { form }) as never);
		expect(sent).toMatchObject({ result: { kind: 'queued', messageId: 'm-1', held: false } });
		expect((sent as { key: string }).key).not.toBe(key);
		expect(fake.calls.map((c) => c.headers.get('idempotency-key'))).toEqual([key, key]);
		expect(fake.calls.map((c) => c.headers.get('x-forwarded-for'))).toEqual([
			'203.0.113.9',
			'203.0.113.9'
		]);
	});
});
