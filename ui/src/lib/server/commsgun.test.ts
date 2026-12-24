import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { CommsgunService } from '../gen/commsgun/v1/commsgun_pb.js';
import { fakeApi, hang, refuse, TEST_TOKEN, type Handler } from '../testing/api.js';
import { section, stats } from './commsgun.js';

// section() is what keeps one failed call from blanking a page (UI-03), as legacy createApi's ApiResult did.
const FILTER = { filter: { recipient: 'secret-recipient@example.test' } };

let errors: ReturnType<typeof vi.spyOn>;
beforeEach(() => {
	errors = vi.spyOn(console, 'error').mockImplementation(() => {});
});
afterEach(() => errors.mockRestore());

const logged = () => errors.mock.calls.map((c: unknown[]) => JSON.parse(String(c[0])));

async function getStats(answer: Handler, timeoutMs?: number) {
	const { api } = fakeApi({ GetStats: answer });
	const client = api.service(CommsgunService);
	return section('GetStats', client.getStats(FILTER, { timeoutMs }), stats);
}

describe('section', () => {
	it('maps a network error and a timeout to unavailable', async () => {
		expect(
			await getStats(() => {
				throw new TypeError('fetch failed');
			})
		).toEqual({ ok: false, reason: 'unavailable' });
		expect(await getStats(() => hang, 20)).toEqual({ ok: false, reason: 'unavailable' });
	});

	it('maps unavailable, a refused request, not found and permission denied to theirs, anything else to error', async () => {
		expect(await getStats(() => refuse('unavailable'))).toEqual({
			ok: false,
			reason: 'unavailable'
		});
		expect(await getStats(() => refuse('not_found'))).toEqual({ ok: false, reason: 'not_found' });
		expect(await getStats(() => refuse('permission_denied'))).toEqual({
			ok: false,
			reason: 'forbidden'
		});
		expect(await getStats(() => refuse('invalid_argument', 'invalid_range'))).toEqual({
			ok: false,
			reason: 'invalid'
		});
		expect(await getStats(() => refuse('internal'))).toEqual({ ok: false, reason: 'error' });
	});

	it('returns the mapped answer of a call that succeeds', async () => {
		const res = await getStats(() => ({ bucketSeconds: '60', totals: { sent: '3' } }));
		expect(res.ok && res.data.totals.sent).toBe(3);
		expect(res.ok && res.data.bucketSeconds).toBe(60);
	});
});

describe('section failure log', () => {
	it.each([
		['a 503', () => refuse('unavailable', 'unavailable: secret-recipient@example.test'), 503],
		['an internal error', () => refuse('internal', 'boom secret-recipient@example.test'), 500],
		['a refused request', () => refuse('invalid_argument', 'filter_too_long'), 400],
		[
			'a network error',
			() => {
				throw new TypeError('fetch failed secret-recipient@example.test');
			},
			504
		]
	])('logs one fixed-shape line to stderr for %s', async (_name, answer, status) => {
		await getStats(answer);
		expect(logged()).toEqual([
			{ level: 'error', msg: 'admin api call failed', rpc: 'GetStats', status }
		]);
		const line = String(errors.mock.calls[0][0]);
		for (const secret of [
			TEST_TOKEN,
			'secret-recipient',
			'boom',
			'fetch failed',
			'filter_too_long'
		]) {
			expect(line).not.toContain(secret);
		}
	});

	it('logs one line for a timeout', async () => {
		await getStats(() => hang, 20);
		expect(logged()).toEqual([
			{ level: 'error', msg: 'admin api call failed', rpc: 'GetStats', status: 504 }
		]);
	});

	it('logs nothing for a success, a missing record or a refused person', async () => {
		await getStats(() => ({}));
		await getStats(() => refuse('not_found'));
		await getStats(() => refuse('permission_denied'));
		expect(errors).not.toHaveBeenCalled();
	});
});
