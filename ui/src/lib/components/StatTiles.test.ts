import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import { textOf } from '../testing/html.js';
import type { Totals } from '../types.js';
import StatTiles from './StatTiles.svelte';

const totals: Totals = {
	enqueued: 40,
	sent: 36,
	delivered: 30,
	bounced: 3,
	complained: 1,
	failed: 2,
	expired: 3,
	retries: 4,
	queuedNow: 6
};
const text = (t: Totals) => textOf(render(StatTiles, { props: { totals: t } }).body);

describe('StatTiles', () => {
	it('mixed outcomes: every tile is exact, and Failed notes the expired beside its own number', () => {
		expect(text(totals)).toBe(
			'Delivered 30 Sent 36 Queued now 6 Bounced 3 Failed 2 + 3 expired Retries 4 ' +
				'Sent = accepted by the provider; Delivered = confirmed later'
		);
	});

	it('says nothing about expired when none expired', () => {
		const t = text({ ...totals, expired: 0 });
		expect(t).toContain('Failed 2 Retries');
		expect(t).not.toContain('expired');
	});
});
