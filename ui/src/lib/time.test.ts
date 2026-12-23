import { describe, expect, it } from 'vitest';
import {
	barText,
	bucketLabel,
	byDay,
	clock,
	dayHeading,
	dayLabel,
	dayTime,
	sameDay,
	shortTime,
	stamps,
	when,
	zoneName
} from './time.js';

const at = (iso: string) => new Date(iso);
const DAY_S = 86400;
const now = at('2026-12-23T08:38:00.000Z');

describe('times of the app', () => {
	it('are clock times on 24 hours, with seconds only where asked', () => {
		expect(clock(at('2026-12-22T08:37:05Z'), 'Europe/Madrid')).toBe('09:37');
		expect(clock(at('2026-12-22T08:37:05Z'), 'Europe/Madrid', true)).toBe('09:37:05');
		expect(clock(at('2026-12-22T00:05:00Z'), 'UTC')).toBe('00:05');
	});

	it('name a day without its year in the current year, and with it in another', () => {
		expect(dayLabel(at('2026-12-22T08:37:05Z'), now, 'UTC')).toBe('22 Dec');
		expect(dayLabel(at('2026-09-02T08:37:05Z'), now, 'UTC')).toBe('2 Sep');
		expect(dayLabel(at('2025-12-22T08:37:05Z'), now, 'UTC')).toBe('22 Dec 2025');
		expect(dayTime(at('2026-01-05T00:00:00Z'), now, 'Europe/Madrid')).toBe('5 Jan, 01:00');
	});

	it('have the day before them only when it is not today', () => {
		expect(shortTime(at('2026-12-23T07:00:00Z'), now, 'UTC')).toBe('07:00');
		expect(shortTime(at('2026-12-24T00:00:00Z'), now, 'Europe/Madrid')).toBe('24 Dec, 01:00');
		// The same instant is still today west of UTC.
		expect(shortTime(at('2026-12-24T00:00:00Z'), now, 'America/New_York')).toBe('19:00');
		expect(when(at('2026-12-24T00:00:00Z'), now, 'Europe/Madrid')).toBe('24 Dec, 01:00');
		expect(when(at('2026-12-24T00:00:00Z'), now, 'America/New_York')).toBe('at 19:00');
	});

	it('of one message have the day on the first one and wherever it changes', () => {
		const dates = ['2026-12-23T08:30:46Z', '2026-12-23T08:30:47Z', '2026-12-24T08:30:46Z'].map(at);
		expect(stamps(dates, now, 'Europe/Madrid')).toEqual([
			'23 Dec, 09:30:46',
			'09:30:47',
			'24 Dec, 09:30:46'
		]);
		expect(stamps(dates, now, 'Pacific/Auckland')).toEqual([
			'23 Dec, 21:30:46',
			'21:30:47',
			'24 Dec, 21:30:46'
		]);
		// Seen from Honolulu the two instants of the morning are on the evening before.
		expect(stamps(dates, now, 'Pacific/Honolulu')[0]).toBe('22 Dec, 22:30:46');
		expect(stamps([], now, 'UTC')).toEqual([]);
	});

	it('head a day of a list with Today, or its date', () => {
		expect(dayHeading(at('2026-12-23T00:10:00Z'), now, 'UTC')).toBe('Today');
		expect(dayHeading(at('2026-12-22T23:50:00Z'), now, 'UTC')).toBe('22 Dec');
		expect(dayHeading(at('2026-12-22T23:50:00Z'), now, 'Asia/Tokyo')).toBe('Today');
		expect(dayHeading(at('2025-12-31T12:00:00Z'), now, 'UTC')).toBe('31 Dec 2025');
	});

	it('split days in the zone they are written in, across a change of daylight saving time', () => {
		// Madrid leaves summer time on 25 October 2026: that day has 25 hours.
		expect(sameDay(at('2026-10-24T22:00:00Z'), at('2026-10-25T22:59:59Z'), 'Europe/Madrid')).toBe(
			true
		);
		expect(sameDay(at('2026-10-25T22:59:59Z'), at('2026-10-25T23:00:00Z'), 'Europe/Madrid')).toBe(
			false
		);
		expect(clock(at('2026-10-25T00:30:00Z'), 'Europe/Madrid')).toBe('02:30');
		expect(clock(at('2026-10-25T01:30:00Z'), 'Europe/Madrid')).toBe('02:30');
		// New York enters it on 8 March 2026: that day has 23 hours.
		expect(clock(at('2026-03-08T06:59:00Z'), 'America/New_York')).toBe('01:59');
		expect(clock(at('2026-03-08T07:00:00Z'), 'America/New_York')).toBe('03:00');
		expect(sameDay(at('2026-03-08T05:00:00Z'), at('2026-03-09T03:59:00Z'), 'America/New_York')).toBe(
			true
		);
	});
});

describe('the zone', () => {
	it('is named without an offset, so it holds for a list on both sides of a time change', () => {
		expect(zoneName('Europe/Madrid')).toBe('Central European Time');
		expect(zoneName('America/New_York')).toBe('Eastern Time');
		expect(zoneName('Asia/Tokyo')).toBe('Japan Standard Time');
	});

	it('is UTC by its own name', () => {
		expect(zoneName('UTC')).toBe('UTC');
		expect(zoneName('Etc/UTC')).toBe('UTC');
	});
});

describe('bucketLabel', () => {
	const d = at('2026-12-17T09:00:00Z');

	it('has the date over 24 hours, and the clock time alone up to then', () => {
		expect(bucketLabel(d, 3600, 7 * DAY_S, now, 'Europe/Madrid')).toBe('17 Dec, 10:00');
		expect(bucketLabel(d, 3600, 3 * DAY_S, now, 'Europe/Madrid')).toBe('17 Dec, 10:00');
		expect(bucketLabel(d, 900, DAY_S, now, 'Europe/Madrid')).toBe('10:00');
		expect(bucketLabel(d, 60, 3600, now, 'Europe/Madrid')).toBe('10:00');
	});

	it.each(['America/New_York', 'Europe/Madrid', 'Asia/Tokyo', 'Pacific/Auckland'])(
		'writes a bucket of a day as its own UTC day, seen from %s',
		(zone) => {
			expect(bucketLabel(at('2026-12-23T00:00:00Z'), DAY_S, 30 * DAY_S, now, zone)).toBe('23 Dec');
			expect(bucketLabel(at('2026-11-24T00:00:00Z'), DAY_S, 30 * DAY_S, now, zone)).toBe('24 Nov');
		}
	);

	it('keeps shorter buckets in the zone, on both sides of a time change', () => {
		const label = (iso: string) => bucketLabel(at(iso), 3600, 3 * DAY_S, now, 'Europe/Madrid');
		expect(label('2026-10-25T00:00:00Z')).toBe('25 Oct, 02:00');
		expect(label('2026-10-25T01:00:00Z')).toBe('25 Oct, 02:00');
		expect(label('2026-10-25T02:00:00Z')).toBe('25 Oct, 03:00');
	});
});

describe('barText', () => {
	// The steps of the API's BucketSteps and BucketLast.
	it.each([
		[60, 'minute'],
		[300, '5 minutes'],
		[900, '15 minutes'],
		[3600, 'hour'],
		[21_600, '6 hours'],
		[86_400, 'day']
	])('a bar of %d s is one per %s', (seconds, text) => expect(barText(seconds)).toBe(text));
});

describe('byDay', () => {
	const rows = ['2026-12-23T07:30:00Z', '2026-12-23T00:10:00Z', '2026-12-22T15:30:00Z'];
	const days = (zone: string) =>
		byDay(rows, at, now, zone).map(({ day, items }) => [day, ...items]);

	it('splits a list where the day changes in the zone, and keeps its order', () => {
		expect(days('UTC')).toEqual([
			['Today', rows[0], rows[1]],
			['22 Dec', rows[2]]
		]);
		expect(days('America/New_York')).toEqual([
			['Today', rows[0]],
			['22 Dec', rows[1], rows[2]]
		]);
		expect(days('Asia/Tokyo')).toEqual([['Today', ...rows]]);
		expect(byDay([], at, now, 'UTC')).toEqual([]);
	});
});
