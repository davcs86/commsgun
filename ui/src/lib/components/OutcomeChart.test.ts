import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import type { SeriesPoint, Stats } from '../types.js';
import { withoutComments } from '../testing/html.js';
import OutcomeChart from './OutcomeChart.svelte';

const zero: Omit<SeriesPoint, 't'> = {
	enqueued: 0,
	sent: 0,
	delivered: 0,
	bounced: 0,
	complained: 0,
	failed: 0,
	expired: 0,
	retries: 0
};

const stats = (over: Partial<Stats>): Stats => ({
	from: '2026-11-13T10:00:00Z',
	to: '2026-11-13T10:05:00Z',
	bucketSeconds: 60,
	totals: { ...zero, queuedNow: 0 },
	series: [],
	byErrorType: [],
	byApp: [],
	...over
});

const html = (s: Stats) => withoutComments(render(OutcomeChart, { props: { stats: s } }).body);

describe('OutcomeChart', () => {
	it('draws the stacked outcomes with a summary, a legend of exact totals and the data table', () => {
		const body = html(
			stats({
				totals: { ...zero, sent: 9, delivered: 6, failed: 2, expired: 1, queuedNow: 0 },
				series: [
					{ ...zero, t: '2026-11-13T10:01:00.000Z', delivered: 4, failed: 2 },
					{ ...zero, t: '2026-11-13T10:03:00.000Z', delivered: 2, expired: 1 }
				]
			})
		);
		expect(body).toContain(
			'aria-label="Outcomes per bucket: Delivered 6, Complained 0, Bounced 0, Failed 2, Expired 1"'
		);
		expect(body).toContain('viewBox="0 0 5 100"');
		// One mark per outcome present in a bucket: 4 delivered + 2 failed, 2 delivered + 1 expired.
		expect(body.match(/<rect /g)).toHaveLength(4);
		expect(body).toContain('fill-(--outcome-failed)');
		expect(body).not.toContain('outcome-sent');
		expect(body).toMatch(/Delivered\s*<span[^>]*>6<\/span>/);
		expect(body).toContain('Chart data');
		// The server renders UTC; the browser's zone replaces it after hydration.
		expect(body).toMatch(/<th[^>]*scope="row"[^>]*>10:01<\/th>/);
		expect(body).toMatch(/<th[^>]*scope="row"[^>]*>10:03<\/th>/);
	});

	it('says why there is no chart instead of drawing an empty plot', () => {
		expect(html(stats({}))).toContain('No messages in this range');
		const sentOnly = html(stats({ totals: { ...zero, sent: 3, queuedNow: 0 } }));
		expect(sentOnly).toContain('No outcomes yet in this range');
		expect(sentOnly).not.toContain('<svg');
	});
});
