import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { ProbeResult } from '../../../lib/probe.js';

// What the open tab remembers of a probe. Try again after choices that failed is here too: the run's API never fails
// the choices alone, so an e2e test cannot reach it.
vi.mock('$app/env', () => ({ browser: true }));
const { page, preloadData, refreshAll } = vi.hoisted(() => ({
	page: { data: {} as Record<string, unknown> },
	preloadData: vi.fn(),
	refreshAll: vi.fn()
}));
vi.mock('$app/state', () => ({ page }));
vi.mock('$app/navigation', () => ({ goto: vi.fn(), preloadData, refreshAll }));

const { Probe, lastProbe } = await import('./last-probe.svelte.js');

const OK = { ok: true, data: { app: 'ops', available: true, channels: [] } } as const;
const DOWN = { ok: false, reason: 'unavailable' } as const;
const data = (username = 'morgan') => ({ key: 'k', options: OK, username }) as never;
const open = (username?: string) => lastProbe(data(username), null);
const queued: ProbeResult = { kind: 'queued', messageId: 'm-1', held: false };

/** A probe that is sent from the form that is open. */
function sent() {
	const last = open();
	const probe = new Probe('morgan', 'email', 'me@example.com', 'k-1');
	const answered = probe.send();
	last.probe = probe;
	return { last, probe, answered };
}

beforeEach(() => {
	vi.resetAllMocks();
	page.data = {};
	open('nobody');
});

describe('the last probe', () => {
	it('is there for the next form while its answer is awaited, and after no answer', () => {
		const { probe, answered } = sent();
		expect(open().probe).toBe(probe);
		answered({ kind: 'no_answer' });
		expect(open().probe).toBe(probe);
	});

	it('stays after a later failure, which cannot tell what became of the first try', () => {
		const { probe, answered } = sent();
		answered({ kind: 'no_answer' });
		probe.send()({ kind: 'offline' });
		expect(probe).toMatchObject({ lost: true, result: { kind: 'offline' } });
		expect(open().probe).toBe(probe);
	});

	it.each<ProbeResult>([queued, { kind: 'offline' }, { kind: 'stale' }])(
		'is gone from the next form once its fate is known: %j',
		(result) => {
			const { answered } = sent();
			answered(result);
			expect(open().probe).toBeNull();
		}
	);

	it('is gone once it was taken, whatever a try before had', () => {
		const { probe, answered } = sent();
		answered({ kind: 'no_answer' });
		probe.send()(queued);
		expect(probe.lost).toBe(false);
		expect(open().probe).toBeNull();
	});

	it('never reaches somebody else, nor comes back after them', () => {
		const { answered } = sent();
		answered({ kind: 'no_answer' });
		expect(open('riley').probe).toBeNull();
		expect(open('morgan').probe).toBeNull();
	});

	it('never reaches somebody else who goes Forward to the sheet of the person before', () => {
		const { answered } = sent();
		answered({ kind: 'no_answer' });
		page.data = { user: { username: 'riley' } };
		expect(open('morgan').probe).toBeNull();
	});
});

describe('two tries on their way', () => {
	it('the older one has no say while the newer one waits, but for what it leaves open', () => {
		const { probe, answered } = sent();
		const newer = probe.send();
		expect(answered({ kind: 'no_answer' })).toBe(false);
		expect(probe.result).toBeNull();
		expect(newer({ kind: 'offline' })).toBe(true);
		expect(probe).toMatchObject({ lost: true, result: { kind: 'offline' } });
	});

	it('the first that is taken has the last word', () => {
		const { probe, answered } = sent();
		const newer = probe.send();
		expect(answered(queued)).toBe(true);
		expect(newer({ kind: 'no_answer' })).toBe(false);
		expect(newer(queued)).toBe(false);
		expect(probe).toMatchObject({ lost: false, result: queued });
	});
});

describe('the choices', () => {
	it('are what Try again has loaded, also after an answer whose own choices failed', async () => {
		const { last } = sent();
		last.options = DOWN;
		preloadData.mockResolvedValue({ type: 'loaded', status: 200, data: data() });
		await last.tryAgain(true);
		expect(last.options).toEqual(OK);
	});

	it('are what Try again has loaded on the page /probe too, whose component is not made anew', async () => {
		const { last } = sent();
		last.options = DOWN;
		page.data = { options: DOWN };
		refreshAll.mockImplementation(async () => void (page.data = { options: OK }));
		await last.tryAgain(false);
		expect(last.options).toEqual(OK);
	});

	it('on the page are a new object when they failed again, which is announced again', async () => {
		const { last } = sent();
		last.options = DOWN;
		page.data = { options: DOWN };
		refreshAll.mockResolvedValue(undefined);
		await last.tryAgain(false);
		expect(last.options).toEqual(DOWN);
		expect(last.options).not.toBe(DOWN);
	});

	it('of a sheet stay when the page /probe that asked for them is gone by the answer', async () => {
		const { last } = sent();
		page.data = { options: DOWN };
		refreshAll.mockImplementation(async () => {
			page.data = { stats: {} };
			open();
		});
		await last.tryAgain(false);
		expect(last.options).toEqual(OK);
	});

	it('stay, but as a new object that is announced again, when nothing came', async () => {
		const { last } = sent();
		last.options = DOWN;
		preloadData.mockResolvedValue({ type: 'error', status: 502 });
		await last.tryAgain(true);
		expect(last.options).toEqual(DOWN);
		expect(last.options).not.toBe(DOWN);
	});

	it('of a form that opens are its own', () => {
		sent().last.options = DOWN;
		expect(open().options).toEqual(OK);
	});
});
