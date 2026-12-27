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
const NOW = new Date('2026-11-13T12:00:00Z');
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
	const props = { data: { now: NOW, filters: parseFilters(qs, NOW), ...data } };
	return withoutComments(render(ListPage, { props } as never).body);
}

function detailPage(path: string, data: Record<string, unknown>) {
	at.page.url = new URL(path, 'http://ui.test');
	const props = { data: { now: NOW, ...data } };
	return withoutComments(render(DetailPage, { props } as never).body);
}

/** body from the element that carries marker on. */
const from = (body: string, marker: string) =>
	body.slice(body.lastIndexOf('<', body.indexOf(marker)));

const shown = (m: Message, attempts: Attempt[] = []) =>
	detailPage(`/messages/${m.id}`, { detail: { ok: true, data: { message: m, attempts } } });

const attempt = (n: number, over: Partial<Attempt> = {}): Attempt => ({
	n,
	startedAt: '2026-11-13T10:00:01.000Z',
	durationMs: 1000,
	outcome: 'retryable',
	errorType: 'provider_unavailable',
	providerStatus: 503,
	providerError: 'server_error',
	message: 'try later',
	providerLabel: 'Resend',
	...over
});
const ACCEPTED: Partial<Attempt> = {
	outcome: 'accepted',
	errorType: null,
	providerStatus: 200,
	providerError: null,
	message: ''
};

describe('the message list with its API down', () => {
	it('answers with the list and the facets as unavailable, not an error page', async () => {
		use({ ListMessages: () => refuse('unavailable'), GetFacets: () => refuse('unavailable') });
		const data = await loadList('/messages?range=7d');
		expect([data.messages, data.facets]).toEqual([down, down]);
	});

	it('names what is missing, with Try again, and keeps the filters as text fields', () => {
		const body = listPage('/messages?range=7d&app=homelab', { messages: down, facets: down });
		const text = textOf(body);
		expect(text).toContain('Messages Created in the last 7 days');
		expect(text).toContain('Couldn’t load the messages. Try again in a moment. Try again');
		expect(elements(body, 'a')).toContainEqual(
			expect.objectContaining({ href: '/messages?range=7d&amp;app=homelab' })
		);
		const app = elements(body, 'input').filter((i) => i.name === 'app' && i.type !== 'hidden');
		expect(app).toEqual([expect.objectContaining({ value: 'homelab' })]);
		expect(text).not.toContain('No messages');
	});

	it('leaves a page that the API refuses for the newest one, and keeps one it did not answer', async () => {
		const facets = { ok: true, data: { apps: [], errorTypes: [] } };
		const actions = (body: string) =>
			elements(body, 'a')
				.filter((a) => a.class?.includes('underline'))
				.map((a) => a.href);
		use({ ListMessages: () => refuse('invalid_argument', 'invalid_cursor') });
		const { messages } = await loadList('/messages?range=7d&cursor=nope');
		expect(messages).toEqual({ ok: false, reason: 'invalid' });
		const refused = listPage('/messages?range=7d&cursor=nope', { messages, facets });
		expect(actions(refused)).toEqual(['/messages?range=7d']);
		const unanswered = listPage('/messages?range=7d&cursor=c1', { messages: down, facets });
		expect(actions(unanswered)).toEqual(['/messages?range=7d&amp;cursor=c1']);
	});
});

describe('the message list', () => {
	const facets = { ok: true, data: { apps: ['homelab'], errorTypes: [] } };
	const listed = (path: string, items: Message[] = [], nextCursor: string | null = null) =>
		listPage(path, { facets, messages: { ok: true, data: { items, nextCursor } } });
	const href = (body: string, text: string) => {
		const at = body.lastIndexOf('<a', body.lastIndexOf(text));
		return elements(body.slice(at), 'a')[0].href.replaceAll('&amp;', '&');
	};

	it('empty because of its filters offers to clear them, the state too, and keeps the range', () => {
		for (const qs of ['state=failed', 'recipient=me%40example.com', 'state=failed&app=homelab']) {
			const body = listed(`/messages?range=7d&${qs}`);
			expect(textOf(body)).toContain('No messages match these filters Clear filters');
			expect(href(body, 'Clear filters')).toBe('/messages?range=7d');
		}
	});

	it('empty without a filter says so and offers the longest range, unless it shows that one', () => {
		const body = listed('/messages');
		expect(textOf(body)).toContain('No messages in this range Show the last 30 days');
		expect(href(body, 'Show the last 30 days')).toBe('/messages?range=30d');
		expect(textOf(listed('/messages?range=30d'))).toContain('No messages in this range');
		expect(textOf(listed('/messages?range=30d'))).not.toContain('Show the last 30 days');
	});

	it('past its last page says that there are no more, and offers the newest page alone', () => {
		for (const qs of ['range=1h', 'range=1h&state=failed']) {
			const body = listed(`/messages?${qs}&cursor=c9`);
			const text = textOf(body);
			expect(text).toMatch(/ No more messages here Newest$/);
			expect(text).not.toMatch(/No messages|Show the last|Clear filters/);
			expect(href(body, 'Newest')).toBe(`/messages?${qs}`);
		}
	});

	it('says which range it shows, a custom one with its dates', () => {
		expect(textOf(listed('/messages'))).toContain('Created in the last hour');
		expect(
			textOf(listed('/messages?from=2026-11-12T22:00:00Z&to=2026-11-13T01:30:00Z'))
		).toContain('Created from yesterday 22:00 to today 01:30');
	});

	it('links each message with this list, its page included', () => {
		const body = listed('/messages?range=7d&state=failed&cursor=c1&x=1', [message()], 'c2');
		expect(elements(body, 'a').filter((a) => a.href?.startsWith('/messages/'))[0].href).toBe(
			`/messages/msg-0006?list=${encodeURIComponent('range=7d&state=failed&cursor=c1')}`
		);
		expect(textOf(body)).toMatch(/Newest Older$/);
		expect(textOf(listed('/messages', [message()]))).not.toContain('Newest');
	});

	it('to an account without the role shows the refusal and no controls', () => {
		const forbidden = { ok: false, reason: 'forbidden' };
		const body = listPage('/messages', { messages: forbidden, facets: forbidden });
		expect(textOf(body)).toBe(
			'Messages Your account can sign in but cannot read messages. Ask an administrator for access.'
		);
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
		expect(textOf(body)).toContain('Message Couldn’t load the message. Try again in a moment.');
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
			/^Enqueued 10:00:00 Sent 10:00:05 Delivered 10:01:00 Expires 14 Nov, 10:00:00 Times are in UTC /
		);
	});

	it('puts what is still to come in the timeline, in the order of time', () => {
		const queued = { state: 'queued', errorType: 'timeout', finalAt: null };
		const steps = (over: Partial<Message>) =>
			textOf(from(shown(message({ ...queued, ...over })), 'data-testid="timeline"')).replace(
				/ Times are in .*/,
				''
			);
		const nextAttemptAt = '2026-11-13T12:05:00.000Z';
		expect(steps({ nextAttemptAt })).toBe(
			'Enqueued 10:00:00 Next attempt 12:05:00 Expires 14 Nov, 10:00:00'
		);
		// A held message waits for a provider, and a time that has passed is no plan.
		const without = 'Enqueued 10:00:00 Expires 14 Nov, 10:00:00';
		expect(steps({ nextAttemptAt, holdReason: 'no_provider' })).toBe(without);
		expect(steps({ nextAttemptAt: '2026-11-13T11:59:00.000Z' })).toBe(without);
	});

	it('leads with the state, the channel and the recipient, and leaves out what has no value', () => {
		const body = shown(message({ provider: null, providerLabel: null }));
		expect(textOf(body)).toMatch(/^‹ Messages Message Failed Email user5@example.com /);
		const fields = textOf(from(body, 'data-testid="metadata"'));
		expect(fields).toBe(
			'App homelab Sender alerts@example.com Attempts 2 Error type Timed out Source IP 192.0.2.10 Body size 1.2 kB Request ID req-0006 ID msg-0006'
		);
	});

	it('of a held email names the email channel', () => {
		const text = textOf(shown(message({ state: 'queued', holdReason: 'no_provider' })));
		expect(text).toContain('Held: no email provider enabled');
	});

	it('of a held SMS says why and when it expires, with no attempts yet', () => {
		const expiresAt = '2026-11-14T10:00:00.000Z';
		const body = shown(
			message({ channel: 'sms', state: 'queued', holdReason: 'no_provider', expiresAt })
		);
		const held = from(body, 'data-testid="held"');
		expect(textOf(held)).toMatch(
			/^Held: no SMS provider enabled Expires 14 Nov, 10:00 /
		);
		expect(textOf(body)).toContain('No attempts yet');
	});

	it('lists the attempts newest first, each with its error in words and the raw answer below', () => {
		const body = shown(message(), [
			attempt(1, { startedAt: '2026-11-12T10:00:01.000Z', durationMs: 180 }),
			attempt(2, { startedAt: '2026-11-13T10:01:00.000Z', durationMs: 10_000 }),
			attempt(3, { startedAt: '2026-11-13T10:02:00.000Z', ...ACCEPTED })
		]);
		const text = textOf(from(body, 'reversed'));
		expect(text).toMatch(
			/^Attempt 3 · Accepted 10:02:00 · 1 s Resend · accepted · HTTP 200 Attempt 2 · Provider unavailable 10:01:00 · 10 s Resend · retryable · provider_unavailable · HTTP 503 · server_error try later Attempt 1 · Provider unavailable Yesterday 10:00:01 · 180 ms /
		);
	});

	it('names the provider each attempt went through', () => {
		const body = shown(message({ state: 'sent', provider: 'mailgun-0a1b2c3d', providerLabel: 'Mailgun EU' }), [
			attempt(1, { outcome: 'permanent', errorType: 'provider_rejected', providerLabel: 'Resend' }),
			attempt(2, { ...ACCEPTED, providerLabel: 'Mailgun EU' }),
			attempt(3, { providerLabel: null })
		]);
		const text = textOf(from(body, 'reversed'));
		expect(text).toContain('Mailgun EU · accepted · HTTP 200');
		expect(text).toContain('Resend · permanent · provider_rejected');
		expect(text).toMatch(/Attempt 3 [^·]*· Provider unavailable 10:00:01 · 1 s retryable/);
		expect(textOf(from(body, 'data-testid="metadata"'))).toContain('Provider Mailgun EU');
	});

	it('leads back to the list it was opened from, and to no other place', () => {
		const m = message();
		const back = (query: string) =>
			elements(detailPage(`/messages/${m.id}${query}`, { detail: { ok: true, data: { message: m, attempts: [] } } }), 'a')[0].href.replaceAll('&amp;', '&');
		const list = 'range=30d&state=failed&app=trackstand&cursor=c1';
		expect(back(`?list=${encodeURIComponent(list)}`)).toBe(`/messages?${list}`);
		expect(back('')).toBe('/messages');
		for (const hostile of ['//evil.test', 'https://evil.test/?range=1h', '/../evil', 'javascript:alert(1)'])
			expect(back(`?list=${encodeURIComponent(hostile)}`)).toBe('/messages');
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
					message: '<svg onload=alert(1)>',
					providerLabel: null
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

describe('the alert above a message', () => {
	const alert = (m: Partial<Message>, attempts: Attempt[] = []) => {
		const body = shown(message(m), attempts);
		if (!body.includes('data-testid="reason"')) return null;
		const at = from(body, 'data-testid="reason"');
		return { role: elements(at, 'div')[0].role, text: textOf(at).split(' Attempts ')[0] };
	};
	const NO_REASON = 'commsgun was given no reason: look it up at the provider with the id below.';
	const finalAt = '2026-11-13T10:07:00.000Z';
	const taken = { providerMessageId: 'pm-1', finalAt, attempts: 1 };

	it("says after how many attempts it failed, the last error and the provider's text", () => {
		expect(alert({ attempts: 2 }, [attempt(2), attempt(1, { errorType: 'timeout' })])).toEqual({
			role: 'alert',
			text: 'Failed after 2 attempts. Provider unavailable (HTTP 503). try later'
		});
		const none = { providerStatus: null, errorType: 'network', message: 'network error' };
		expect(alert({ attempts: 1 }, [attempt(1, none)])?.text).toBe(
			'Failed after 1 attempt. Network error.'
		);
	});

	it('says that an accepted message was refused, bounced or marked as spam later', () => {
		const accepted = [attempt(1, ACCEPTED)];
		expect(alert({ state: 'failed', ...taken }, accepted)?.text).toBe(
			`Failed at 10:07. The provider accepted this message and later refused it. ${NO_REASON}`
		);
		expect(alert({ state: 'bounced', ...taken }, accepted)?.text).toBe(
			`Bounced at 10:07. The provider accepted this message and could not deliver it. ${NO_REASON}`
		);
		expect(alert({ state: 'complained', ...taken }, accepted)?.text).toBe(
			'The recipient marked this message as spam at 10:07.'
		);
		// Without the provider's id there is nothing to look up.
		expect(
			alert({ state: 'bounced', ...taken, providerMessageId: null }, accepted)?.text
		).toMatch(/commsgun was given no reason\.$/);
	});

	it('says that it expired, after how many attempts, and the last error if there was one', () => {
		const expired = { state: 'expired', errorType: 'expired', finalAt };
		expect(alert({ ...expired, attempts: 2 }, [attempt(1), attempt(2)])?.text).toBe(
			'Not sent in time. It expired at 10:07 after 2 attempts. Provider unavailable (HTTP 503). try later'
		);
		expect(alert({ ...expired, attempts: 0 })?.text).toBe(
			'Not sent in time. It expired at 10:07.'
		);
	});

	it('of an earlier day says yesterday, or the date', () => {
		const accepted = [attempt(1, ACCEPTED)];
		const text = (m: Partial<Message>) => alert({ ...taken, ...m }, accepted)?.text;
		const yesterday = '2026-11-12T10:07:00.000Z';
		expect(text({ state: 'bounced', finalAt: yesterday })).toMatch(/^Bounced yesterday 10:07\. /);
		expect(text({ state: 'complained', finalAt: yesterday })).toBe(
			'The recipient marked this message as spam yesterday 10:07.'
		);
		expect(text({ state: 'complained', finalAt: '2026-11-11T10:07:00.000Z' })).toBe(
			'The recipient marked this message as spam 11 Nov, 10:07.'
		);
	});

	it('says which attempt failed and when the next one is, not as an alarm', () => {
		const queued = { state: 'queued', finalAt: null, attempts: 5 };
		const failed = [attempt(5)];
		expect(alert({ ...queued, nextAttemptAt: '2026-11-13T15:37:00Z' }, failed)).toEqual({
			role: 'status',
			text: 'Attempt 5 failed. Next try at 15:37. Provider unavailable (HTTP 503). try later'
		});
		// Its time can pass while the provider is paused.
		expect(alert({ ...queued, nextAttemptAt: '2026-11-13T11:37:00Z' }, failed)?.text).toBe(
			'Attempt 5 failed. Provider unavailable (HTTP 503). try later'
		);
	});

	it('is absent while nothing is wrong', () => {
		for (const state of ['queued', 'sending', 'sent', 'delivered'])
			expect(alert({ state, errorType: null, finalAt: null, attempts: 0 })).toBeNull();
	});
});
