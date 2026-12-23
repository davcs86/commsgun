import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

// Try again inside the sheet: the run's API never fails the choices alone, so an e2e test cannot reach it.
const { goto, preloadData } = vi.hoisted(() => ({ goto: vi.fn(), preloadData: vi.fn() }));
vi.mock('$app/navigation', () => ({ goto, preloadData }));

const { probeData, reloadProbe } = await import('./sheet.js');

const loaded = { type: 'loaded', status: 200, data: { key: 'k', options: { ok: true } } };
const connection = (onLine: boolean) => vi.stubGlobal('navigator', { onLine });

beforeEach(() => {
	vi.resetAllMocks();
	connection(true);
});
afterEach(() => vi.unstubAllGlobals());

describe('probeData', () => {
	it('gives each opening a key of its own, also when the preload was kept', async () => {
		preloadData.mockResolvedValue(loaded);
		const [first, second] = [await probeData('/probe'), await probeData('/probe')];
		expect(first).toMatchObject({ options: { ok: true } });
		expect(first?.key).not.toBe('k');
		expect(second?.key).not.toBe(first?.key);
	});
});

describe('reloadProbe', () => {
	it('brings the choices into the sheet, asking anew each time', async () => {
		preloadData.mockResolvedValue(loaded);
		expect(await reloadProbe(1)).toMatchObject({ options: { ok: true } });
		await reloadProbe(2);
		expect(new Set(preloadData.mock.calls.map(([href]) => href)).size).toBe(2);
		expect(goto).not.toHaveBeenCalled();
	});

	it.each([
		['the session has ended', { type: 'redirect', status: 303, location: '/login?next=/probe' }],
		['the page is refused', { type: 'loaded', status: 403, data: {} }],
		['the server fails', { type: 'error', status: 502, error: { message: 'Bad gateway' } }]
	])('goes to the page when %s', async (_name, answer) => {
		preloadData.mockResolvedValue(answer);
		expect(await reloadProbe(1)).toBeNull();
		expect(goto.mock.calls).toEqual([['/probe']]);
	});

	it('stays in the sheet without a connection', async () => {
		connection(false);
		preloadData.mockResolvedValue({ type: 'error', status: 500, error: { message: '' } });
		expect(await reloadProbe(1)).toBeNull();
		expect(goto).not.toHaveBeenCalled();
	});
});
