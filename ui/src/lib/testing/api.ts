// Test helpers: the kit's real API client over a fake fetch, and a request event, for the server modules' tests.
import { createApiClient, type ApiClient } from '@hom3lab/tenant-kit-server';
import type { RequestEvent } from '@sveltejs/kit';

/** The internal token the fake client sends; a test checks that no log line carries it. */
export const TEST_TOKEN = 'test-internal-token-0123456789abcdef';

/** A Connect refusal: its code (as the wire names it) and its message, the API's error name. */
export const refuse = (code: string, message = code) => ({ refuse: { code, message } });
/** An answer that never comes: the call ends when its deadline aborts it. */
export const hang = { hang: true } as const;

type Answer = Record<string, unknown> | ReturnType<typeof refuse> | typeof hang | Response;
/** How a fake method answers a request's JSON body. */
export type Handler = (body: Record<string, unknown>) => Answer | Promise<Answer>;

const STATUS: Record<string, number> = {
	invalid_argument: 400,
	failed_precondition: 400,
	permission_denied: 403,
	not_found: 404,
	already_exists: 409,
	resource_exhausted: 429,
	internal: 500,
	unavailable: 503
};

export type Call = { rpc: string; body: Record<string, unknown>; headers: Headers };

/**
 * A client whose CommsgunService answers from handlers, by method name: an object is the response's JSON, refuse()
 * a refusal, hang a call that times out, a Response itself; a handler may also throw, as fetch does when the network
 * fails. A method without a handler answers an empty response. calls records each request.
 */
export function fakeApi(handlers: Record<string, Handler> = {}) {
	const calls: Call[] = [];
	const fetch = async (input: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
		const rpc = String(input).split('/').at(-1) ?? '';
		const raw = init?.body;
		const text = raw instanceof Uint8Array ? new TextDecoder().decode(raw) : String(raw ?? '{}');
		const body = JSON.parse(text || '{}') as Record<string, unknown>;
		calls.push({ rpc, body, headers: new Headers(init?.headers) });
		const answer = await (handlers[rpc] ?? (() => ({})))(body);
		if (answer instanceof Response) return answer;
		if ('hang' in answer) {
			return new Promise((_, reject) => {
				init?.signal?.addEventListener('abort', () => reject(init.signal?.reason));
			});
		}
		if ('refuse' in answer) {
			const { code, message } = answer.refuse as { code: string; message: string };
			return Response.json({ code, message }, { status: STATUS[code] ?? 500 });
		}
		return Response.json(answer);
	};
	const api: ApiClient = createApiClient({
		baseUrl: 'http://api.test',
		internalToken: TEST_TOKEN,
		appName: 'commsgun',
		fetch: fetch as typeof globalThis.fetch
	});
	return { api, calls };
}

/** A request event as a load or an action sees it; form is the posted form, if any. */
export function fakeEvent(
	url: string,
	{
		params = {},
		form,
		permissions = []
	}: { params?: Record<string, string>; form?: Record<string, string>; permissions?: string[] } = {}
): RequestEvent {
	const body = new URLSearchParams(form ?? {});
	return {
		url: new URL(url, 'http://ui.test'),
		params,
		cookies: { get: () => undefined },
		getClientAddress: () => '203.0.113.9',
		locals: { user: Promise.resolve({ username: 'tester', roles: [], permissions }) },
		request: new Request(new URL(url, 'http://ui.test'), form ? { method: 'POST', body } : {})
	} as unknown as RequestEvent;
}
