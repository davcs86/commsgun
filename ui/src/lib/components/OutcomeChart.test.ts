import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import type { SeriesPoint, Stats } from '../types.js';
import { textOf, withoutComments } from '../testing/html.js';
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

const now = new Date('2026-02-10T12:00:00Z');
const html = (s: Stats) =>
	withoutComments(render(OutcomeChart, { props: { stats: s, now } }).body);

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
			'aria-label="Outcomes per minute: Delivered 6, Complained 0, Bounced 0, Failed 2, Expired 1"'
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

	const oneFailed = (over: Partial<Stats>) => ({
		totals: { ...zero, failed: 1, queuedNow: 0 },
		series: [{ ...zero, t: over.from ?? '', failed: 1 }],
		...over
	});

	it('prints the tallest bar and 0 as its scale, so one failed message does not look like many', () => {
		const one = textOf(html(stats(oneFailed({ from: '2026-11-13T10:00:00Z' }))));
		expect(one).toContain('Messages per minute, UTC 1 0 10:00');
		const many = stats({
			totals: { ...zero, delivered: 40, failed: 2, queuedNow: 0 },
			series: [
				{ ...zero, t: '2026-11-13T10:01:00.000Z', delivered: 38, failed: 2 },
				{ ...zero, t: '2026-11-13T10:03:00.000Z', delivered: 2 }
			]
		});
		expect(textOf(html(many))).toContain('Messages per minute, UTC 40 0 10:00');
	});

	const ticks = (over: Partial<Stats>) => {
		const text = textOf(html(stats(oneFailed(over))));
		return text.slice(text.indexOf(' 1 0 ') + 5, text.indexOf(' Delivered'));
	};

	it('dates its ticks over 24 hours, and the first and last one at 24 hours', () => {
		expect(
			ticks({ from: '2026-01-10T10:00:00Z', to: '2026-01-17T10:00:00Z', bucketSeconds: 3600 })
		).toBe('10 Jan, 10:00 13 Jan, 21:00 17 Jan, 09:00');
		expect(
			ticks({ from: '2026-01-10T10:00:00Z', to: '2026-01-11T10:00:00Z', bucketSeconds: 900 })
		).toBe('10 Jan, 10:00 21:45 11 Jan, 09:45');
		expect(
			ticks({ from: '2026-01-10T10:00:00Z', to: '2026-01-10T11:00:00Z', bucketSeconds: 60 })
		).toBe('10:00 10:29 10:59');
	});

	it('says how long a bar is, and that days are UTC days', () => {
		const describe = (bucketSeconds: number, to: string) =>
			textOf(html(stats(oneFailed({ from: '2026-01-10T00:00:00Z', to, bucketSeconds }))));
		expect(describe(900, '2026-01-11T00:00:00Z')).toContain('Messages per 15 minutes, UTC');
		expect(describe(86_400, '2026-02-09T00:00:00Z')).toContain('Messages per day, days in UTC');
	});

	it('has a table of two columns: the time under its day, and what happened in words', () => {
		const body = html(
			stats({
				from: '2026-01-10T00:00:00Z',
				to: '2026-01-13T00:00:00Z',
				bucketSeconds: 3600,
				totals: { ...zero, delivered: 7, failed: 1, expired: 1, queuedNow: 0 },
				series: [
					{ ...zero, t: '2026-01-10T09:00:00.000Z', delivered: 3, failed: 1 },
					{ ...zero, t: '2026-01-10T23:00:00.000Z', expired: 1 },
					{ ...zero, t: '2026-01-12T09:00:00.000Z', delivered: 4 }
				]
			})
		);
		const table = textOf(body.slice(body.indexOf('<table'), body.indexOf('</table>')));
		expect(table).toBe(
			'Time Outcomes 10 Jan 09:00 3 delivered, 1 failed 23:00 1 expired 12 Jan 09:00 4 delivered'
		);
		expect(body.split('scope="rowgroup"')).toHaveLength(3);
	});

	it('has no day headings when each bar is a day', () => {
		const body = html(
			stats({
				from: '2026-01-10T00:00:00Z',
				to: '2026-02-09T00:00:00Z',
				bucketSeconds: 86_400,
				totals: { ...zero, delivered: 3, queuedNow: 0 },
				series: [{ ...zero, t: '2026-01-12T00:00:00.000Z', delivered: 3 }]
			})
		);
		const table = textOf(body.slice(body.indexOf('<table'), body.indexOf('</table>')));
		expect(table).toBe('Time Outcomes 12 Jan 3 delivered');
		expect(body).not.toContain('scope="rowgroup"');
	});

	it('says why there is no chart instead of drawing an empty plot', () => {
		expect(html(stats({}))).toContain('No messages in this range');
		const sentOnly = html(stats({ totals: { ...zero, sent: 3, queuedNow: 0 } }));
		expect(sentOnly).toContain('No outcomes yet in this range');
		expect(sentOnly).not.toContain('<svg');
	});
});
