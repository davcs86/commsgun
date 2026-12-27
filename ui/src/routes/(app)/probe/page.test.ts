import { render } from 'svelte/server';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { fakeApi, fakeEvent, hang, refuse, type Handler } from '../../../lib/testing/api.js';
import { elements, textOf } from '../../../lib/testing/html.js';
import type { ProbeResult } from '../../../lib/probe.js';

// The probe with app ops missing, the API down and the answers the e2e run cannot reach (legacy probe.spec.ts's
// setScenario('down') and setProbeMode cases).
const at = vi.hoisted(() => ({ api: undefined as unknown }));
vi.mock('../../../lib/server/api.js', () => ({ server: () => ({ api: at.api }) }));
// What the page hands Try again, which a server render cannot press.
const pressed = vi.hoisted(() => ({
	refreshAll: vi.fn(async () => {}),
	onretry: undefined as ((event: MouseEvent) => Promise<void>) | undefined
}));
vi.mock('$app/navigation', async (actual) => ({
	...(await actual<object>()),
	refreshAll: pressed.refreshAll
}));
vi.mock('$app/state', async (actual) => ({ ...(await actual<object>()), page: { data: {} } }));
vi.mock('../../../lib/components/ApiError.svelte', async (actual) => {
	const { default: ApiError } = await actual<{ default: (...args: unknown[]) => void }>();
	return {
		default: (renderer: unknown, props: Pick<typeof pressed, 'onretry'>) => {
			pressed.onretry = props.onretry;
			ApiError(renderer, props);
		}
	};
});

const { load, actions } = await import('./+page.server.js');
const { default: Page } = await import('./+page.svelte');

const OPS = {
	ok: true,
	data: {
		app: 'ops',
		available: true,
		channels: [
			{
				channel: 'email',
				enabled: true,
				provider: 'fake',
				providerLabels: ['Fake'],
				sender: 'probe@commsgun.test'
			}
		]
	}
};
const page = (options: unknown, form: unknown = null) =>
	render(Page, { props: { data: { key: 'k', options }, form } as never }).body;
const values = { channel: 'email', to: 'me@example.com' };
const answered = (result: ProbeResult) =>
	textOf(page(OPS, { values, key: 'k', lost: false, result }));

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

	it('names the provider, or all of them next in turn first', () => {
		const through = (providerLabels: string[]) => {
			const channel = { ...OPS.data.channels[0], providerLabels };
			return textOf(page({ ok: true, data: { ...OPS.data, channels: [channel] } }));
		};
		expect(through(['Fake'])).toContain('Email Provider: Fake');
		expect(through(['Mailgun EU', 'Resend'])).toContain('Providers in turn: Mailgun EU, Resend');
		expect(through([])).toContain('No provider: held, not delivered');
	});

	it('with the choices down says that they are missing, with Try again, and offers no form', () => {
		const body = page({ ok: false, reason: 'unavailable' });
		expect(textOf(body)).toContain(
			'Couldn’t load the choices. Try again in a moment. Try again'
		);
		expect(elements(body, 'a')).toContainEqual(expect.objectContaining({ href: '/probe' }));
		expect(body).not.toContain('action="/probe"');
	});

	it('Try again loads the page anew by its script, as the link to the same address shows nothing new', async () => {
		page({ ok: false, reason: 'unavailable' });
		expect(pressed.onretry).toBeTypeOf('function');
		await pressed.onretry?.({ preventDefault() {} } as MouseEvent);
		expect(pressed.refreshAll).toHaveBeenCalledOnce();
	});

	it('a send the API did not answer says so, and the form stays to send again', () => {
		const text = answered({ kind: 'unavailable' });
		expect(text).toContain(
			'Couldn’t send. Something went wrong on our side and this wasn’t sent. Try again in a moment. Sends a fixed'
		);
		expect(text).toMatch(/ Send Cancel$/);
	});

	it('an app without a default sender is reported', () => {
		expect(answered({ kind: 'invalid', field: 'from' })).toContain(
			'Couldn’t send. App ops has no default sender configured.'
		);
	});

	it('a probe that was sent has Close where Cancel was; without JavaScript Send stays, for another one', () => {
		const text = answered({ kind: 'queued', messageId: 'm-1', held: false });
		expect(text).toMatch(/ Probe queued\. View message Send Close$/);
		expect(text).not.toContain('Couldn’t send');
	});

	it('a probe without an answer is in the form of the next try, and of no other page', () => {
		const lost = page(OPS, { values, key: 'used', lost: true, result: { kind: 'no_answer' } });
		const fields = (body: string) =>
			Object.fromEntries(elements(body, 'input').map(({ name, value }) => [name, value]));
		expect(fields(lost)).toMatchObject({
			to: 'me@example.com',
			'idempotency-key': 'used',
			lost: 'me@example.com'
		});
		// The server's module serves everybody.
		const next = fields(page(OPS));
		expect(next).toMatchObject({ 'idempotency-key': 'k' });
		expect(next.to || '').toBe('');
		expect(next).not.toHaveProperty('lost');
	});

	it('an account that may not send probes is told so', () => {
		expect(textOf(page({ ok: false, reason: 'forbidden' }))).toContain(
			'Your account can sign in but cannot send probes. Ask an administrator for access.'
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

	const key = '3f2b8c1e-5d4a-4e6f-9a1b-0c2d3e4f5a6b';
	const form = {
		channel: 'email',
		to: 'me@example.com',
		'idempotency-key': key,
		provider_email: 'fake'
	};
	const post = (more = {}) =>
		actions.default(fakeEvent('/probe', { form: { ...form, ...more } }) as never);
	// As Node's fetch rejects: what happened to the connection is the cause's code.
	const network = (code: string, message = 'fetch failed') => () => {
		throw new TypeError(message, { cause: Object.assign(new Error(code), { code }) });
	};

	it.each([
		'ECONNREFUSED',
		'ENOTFOUND',
		'EAI_AGAIN',
		'EHOSTUNREACH',
		'ENETUNREACH',
		'UND_ERR_CONNECT_TIMEOUT'
	])('a send without a connection to the API (%s) was not sent', async (code) => {
		at.api = fakeApi({ SendProbe: network(code) }).api;
		expect(await post()).toMatchObject({
			status: 503,
			data: { key, result: { kind: 'unavailable' } }
		});
	});

	it.each<[string, Handler]>([
		['a closed connection', network('UND_ERR_SOCKET')],
		['a reset connection', network('ECONNRESET')],
		['an answer that was cut off', network('UND_ERR_SOCKET', 'terminated')],
		['an answer that is not the API\'s', () => new Response('Bad gateway', { status: 502 })],
		['an answer without a message', () => ({ requestId: 'r1', messageIds: [] })]
	])('a send that may have arrived has no answer: %s', async (_name, answer) => {
		at.api = fakeApi({ SendProbe: answer }).api;
		expect(await post()).toMatchObject({
			status: 504,
			data: { key, result: { kind: 'no_answer' } }
		});
	});

	it('a send the API was too slow to answer has no answer', async () => {
		vi.useFakeTimers();
		try {
			at.api = fakeApi({ SendProbe: () => hang }).api;
			const answer = post();
			await vi.advanceTimersByTimeAsync(10_000);
			expect(await answer).toMatchObject({
				status: 504,
				data: { key, result: { kind: 'no_answer' } }
			});
		} finally {
			vi.useRealTimers();
		}
	});

	it('a send the API refused was not sent, whatever its reason', async () => {
		for (const [code, status, kind] of [
			['unavailable', 503, 'unavailable'],
			['internal', 500, 'error']
		] as const) {
			at.api = fakeApi({ SendProbe: () => refuse(code) }).api;
			expect(await post()).toMatchObject({ status, data: { key, result: { kind } } });
		}
	});

	it('a send the network failed keeps its key, so sending again is the same probe', async () => {
		let up = false;
		const fake = fakeApi({
			SendProbe: () =>
				up ? { requestId: 'r1', messageIds: ['m-1'], held: false } : network('ECONNRESET')()
		});
		at.api = fake.api;
		expect(await post()).toMatchObject({ data: { key } });

		up = true;
		const sent = await post();
		expect(sent).toMatchObject({ result: { kind: 'queued', messageId: 'm-1', held: false } });
		expect((sent as { key: string }).key).not.toBe(key);
		expect(fake.calls.map((c) => c.headers.get('idempotency-key'))).toEqual([key, key]);
		expect(fake.calls.map((c) => c.headers.get('x-forwarded-for'))).toEqual([
			'203.0.113.9',
			'203.0.113.9'
		]);
	});

	it('a refusal after a try without an answer says that the probe may have been sent', async () => {
		at.api = fakeApi({ SendProbe: () => refuse('unavailable') }).api;
		const refused = async (more = {}) => ((await post(more)) as { data: unknown }).data;
		expect(await refused()).toMatchObject({ lost: false });
		expect(textOf(page(OPS, await refused({ lost: form.to })))).toContain(
			'Couldn’t send again. Something went wrong on our side. Try again in a moment. It may have been sent the first time.'
		);
	});

	it('a key that was used for another content is replaced once, as the probe is another one', async () => {
		let conflicts = 1;
		const fake = fakeApi({
			SendProbe: () =>
				conflicts-- > 0
					? refuse('failed_precondition', 'idempotency_conflict')
					: { requestId: 'r2', messageIds: ['m-2'], held: false }
		});
		at.api = fake.api;
		expect(await post()).toMatchObject({ result: { kind: 'queued', messageId: 'm-2' } });
		const keys = fake.calls.map((c) => c.headers.get('idempotency-key'));
		expect(keys).toHaveLength(2);
		expect(keys[0]).toBe(key);
		expect(keys[1]).not.toBe(key);

		conflicts = 2;
		expect(await post()).toMatchObject({ status: 500, data: { result: { kind: 'error' } } });
		expect(fake.calls).toHaveLength(4);
	});
});
