import { render } from 'svelte/server';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { parseFilters } from '../../../lib/filters.js';
import { fakeApi, fakeEvent, refuse } from '../../../lib/testing/api.js';
import { message } from '../../../lib/testing/fixtures.js';
import { elements, textOf, withoutComments } from '../../../lib/testing/html.js';
import type { Attempt, Message } from '../../../lib/types.js';

// The list and the detail with their API down, and the records the run's fake provider never makes (legacy
// messages.spec.ts's stub scenarios): delivered and held messages, and hostile stored text.
const at = vi.hoisted(() => ({
	page: { url: new URL('http://ui.test/messages'), state: {}, form: null, status: 200 },
	api: undefined as unknown
}));
vi.mock('$app/state', () => ({ page: at.page }));
vi.mock('../../../lib/server/api.js', () => ({ server: () => ({ api: at.api }) }));

const list = await import('./+page.server.js');
const detail = await import('./[id]/+page.server.js');
const { default: ListPage } = await import('./+page.svelte');
const { default: DetailPage } = await import('./[id]/+page.svelte');

const down = { ok: false, reason: 'unavailable' } as const;
const NOT_RESPONDING = 'The delivery API is not responding';
const WIRE_MESSAGE = {
	id: 'msg-0001',
	requestId: 'req-0001',
	app: 'xstockstrat',
	channel: 'email',
	recipient: 'user0@example.com',
	sender: 'alerts@example.com',
	state: 'sent',
	attempts: '1',
	createdAt: '2026-11-13T10:00:00Z'
};

let errors: ReturnType<typeof vi.spyOn>;
beforeEach(() => {
	errors = vi.spyOn(console, 'error').mockImplementation(() => {});
});
afterEach(() => errors.mockRestore());

const use = (handlers: Parameters<typeof fakeApi>[0]) => (at.api = fakeApi(handlers).api);
const loadList = async (path: string) =>
	(await list.load(fakeEvent(path) as never)) as Record<string, unknown>;
const loadDetail = async (id: string) =>
	(await detail.load(fakeEvent(`/messages/${id}`, { params: { id } }) as never)) as Record<
		string,
		unknown
	>;

function listPage(path: string, data: Record<string, unknown>) {
	at.page.url = new URL(path, 'http://ui.test');
	const qs = at.page.url.searchParams;
	const props = { data: { filters: parseFilters(qs, new Date()), ...data } };
	return withoutComments(render(ListPage, { props } as never).body);
}

function detailPage(path: string, data: Record<string, unknown>) {
	at.page.url = new URL(path, 'http://ui.test');
	return withoutComments(render(DetailPage, { props: { data } } as never).body);
}

/** body from the element that carries marker on. */
const from = (body: string, marker: string) =>
	body.slice(body.lastIndexOf('<', body.indexOf(marker)));

const shown = (m: Message, attempts: Attempt[] = []) =>
	detailPage(`/messages/${m.id}`, { detail: { ok: true, data: { message: m, attempts } } });

describe('the message list with its API down', () => {
	it('answers with the list and the facets as unavailable, not an error page', async () => {
		use({ ListMessages: () => refuse('unavailable'), GetFacets: () => refuse('unavailable') });
		const data = await loadList('/messages?range=7d');
		expect([data.messages, data.facets]).toEqual([down, down]);
	});

	it('says the API is not responding, with Retry, and keeps the filters as text fields', () => {
		const body = listPage('/messages?range=7d&app=homelab', { messages: down, facets: down });
		const text = textOf(body);
		expect(text).toContain(`Messages`);
		expect(text).toContain(`${NOT_RESPONDING} Retry`);
		expect(elements(body, 'a')).toContainEqual(
			expect.objectContaining({ href: '/messages?range=7d&amp;app=homelab' })
		);
		const app = elements(body, 'input').filter((i) => i.name === 'app' && i.type !== 'hidden');
		expect(app).toEqual([expect.objectContaining({ value: 'homelab' })]);
		expect(text).not.toContain('No messages match these filters');
	});
});

describe('the message detail', () => {
	it('with its endpoint down answers 200 with the error, while the list still loads', async () => {
		use({
			ListMessages: () => ({ items: [WIRE_MESSAGE] }),
			GetMessage: () => refuse('unavailable')
		});
		const listed = await loadList('/messages');
		expect(listed.messages).toMatchObject({ ok: true, data: { items: [{ id: 'msg-0001' }] } });
		const data = await loadDetail('msg-0001');
		expect(data.detail).toEqual(down);

		const body = detailPage('/messages/msg-0001', data);
		expect(textOf(body)).toContain(`Message ${NOT_RESPONDING} Retry`);
		expect(elements(body, 'a')).toContainEqual(
			expect.objectContaining({ href: '/messages/msg-0001' })
		);
		expect(body).not.toContain('data-testid="metadata"');
	});

	it('of an unknown id is the 404 page', async () => {
		use({ GetMessage: () => refuse('not_found') });
		await expect(loadDetail('does-not-exist')).rejects.toMatchObject({ status: 404 });
	});

	it('of a delivered message has Enqueued, Sent and Delivered in the timeline', () => {
		const body = shown(
			message({
				state: 'delivered',
				errorType: null,
				sentAt: '2026-11-13T10:00:05.000Z',
				finalAt: '2026-11-13T10:01:00.000Z'
			})
		);
		const timeline = textOf(from(body, 'data-testid="timeline"'));
		expect(timeline).toMatch(
			/^Enqueued 2026-11-13 10:00:00 UTC Sent 2026-11-13 10:00:05 UTC Delivered 2026-11-13 10:01:00 UTC /
		);
	});

	it('of a held email names the email channel', () => {
		const text = textOf(shown(message({ state: 'queued', holdReason: 'no_provider' })));
		expect(text).toContain('Held: no email provider configured');
	});

	it('of a held SMS says why and when it expires, with no attempts yet', () => {
		const expiresAt = '2026-11-14T10:00:00.000Z';
		const body = shown(
			message({ channel: 'sms', state: 'queued', holdReason: 'no_provider', expiresAt })
		);
		const held = from(body, 'data-testid="held"');
		expect(textOf(held)).toMatch(
			/^Held: no SMS provider configured Expires 2026-11-14 10:00:00 UTC /
		);
		expect(elements(held, 'time')[0]).toMatchObject({ datetime: expiresAt });
		expect(textOf(body)).toContain('No attempts yet');
	});

	it('shows hostile stored text as text, never markup', () => {
		const body = shown(
			message({
				recipient: '<script>alert(1)</script>@x.io',
				sender: '"><img src=x onerror=alert(1)>',
				errorType: '<b>boom</b>'
			}),
			[
				{
					n: 1,
					startedAt: '2026-11-13T10:00:01.000Z',
					durationMs: 180,
					outcome: 'retryable',
					errorType: 'timeout',
					providerStatus: 503,
					providerError: '<iframe src=//x>',
					message: '<svg onload=alert(1)>'
				}
			]
		);
		for (const tag of ['<script', '<img', '<b>', '<iframe', '<svg onload']) {
			expect(body).not.toContain(tag);
		}
		const text = textOf(body);
		expect(text).toContain('&lt;script>alert(1)&lt;/script>@x.io');
		expect(text).toContain('retryable · timeout · HTTP 503 · &lt;iframe src=//x>');
		expect(text).toContain('&lt;svg onload=alert(1)>');
	});
});
