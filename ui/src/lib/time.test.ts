import { describe, expect, it } from 'vitest';
import {
	atTime,
	barText,
	bucketLabel,
	byDay,
	dayTime,
	sameDay,
	shortTime,
	stamps,
	zoneName
} from './time.js';

const at = (iso: string) => new Date(iso);
const DAY_S = 86400;
const now = at('2026-12-23T08:38:00.000Z');

describe('times of the app', () => {
	it('are clock times on 24 hours, with seconds only where asked', () => {
		expect(shortTime(at('2026-12-23T08:37:05Z'), now, 'Europe/Madrid')).toBe('09:37');
		expect(shortTime(at('2026-12-23T00:05:00Z'), now, 'UTC')).toBe('00:05');
		expect(stamps([at('2026-12-23T08:37:05Z')], now, 'Europe/Madrid')).toEqual(['09:37:05']);
	});

	it('name a day without its year in the current year, and with it in another', () => {
		expect(dayTime(at('2026-09-02T08:37:05Z'), now, 'UTC')).toBe('2 Sep, 08:37');
		expect(dayTime(at('2026-01-05T00:00:00Z'), now, 'Europe/Madrid')).toBe('5 Jan, 01:00');
		expect(dayTime(at('2025-11-22T08:37:05Z'), now, 'UTC')).toBe('22 Nov 2025, 08:37');
	});

	it('call the two nearest days by their names', () => {
		expect(dayTime(at('2026-12-23T07:00:00Z'), now, 'UTC')).toBe('Today 07:00');
		expect(dayTime(at('2026-12-22T07:00:00Z'), now, 'UTC')).toBe('Yesterday 07:00');
		expect(dayTime(at('2026-12-24T07:00:00Z'), now, 'UTC')).toBe('24 Dec, 07:00');
	});

	it('have the day before them only when it is not today', () => {
		expect(shortTime(at('2026-12-23T07:00:00Z'), now, 'UTC')).toBe('07:00');
		expect(shortTime(at('2026-12-24T00:00:00Z'), now, 'Europe/Madrid')).toBe('24 Dec, 01:00');
		// The same instant is still today west of UTC.
		expect(shortTime(at('2026-12-24T00:00:00Z'), now, 'America/New_York')).toBe('19:00');
		expect(atTime(at('2026-12-24T00:00:00Z'), now, 'Europe/Madrid')).toBe('24 Dec, 01:00');
		expect(atTime(at('2026-12-24T00:00:00Z'), now, 'America/New_York')).toBe('at 19:00');
	});

	it('stand inside a sentence, so yesterday has a small letter', () => {
		expect(shortTime(at('2026-12-22T08:37:05Z'), now, 'Europe/Madrid')).toBe('yesterday 09:37');
		expect(atTime(at('2026-12-22T08:37:05Z'), now, 'Europe/Madrid')).toBe('yesterday 09:37');
	});

	it('of one message have the day wherever it changes, and on the first one unless it is today', () => {
		const dates = ['2026-12-23T08:30:46Z', '2026-12-23T08:30:47Z', '2026-12-24T08:30:46Z'].map(at);
		expect(stamps(dates, now, 'Europe/Madrid')).toEqual([
			'09:30:46',
			'09:30:47',
			'24 Dec, 09:30:46'
		]);
		const later = at('2026-12-24T09:00:00Z');
		expect(stamps(dates, later, 'Europe/Madrid')).toEqual([
			'Yesterday 09:30:46',
			'09:30:47',
			'Today 09:30:46'
		]);
		// Seen from Honolulu two days later, the two instants of the morning are on the evening before.
		expect(stamps(dates, at('2026-12-25T09:00:00Z'), 'Pacific/Honolulu')).toEqual([
			'22 Dec, 22:30:46',
			'22:30:47',
			'Yesterday 22:30:46'
		]);
		expect(stamps([], now, 'UTC')).toEqual([]);
	});

	it('split days in the zone they are written in, across a change of daylight saving time', () => {
		// Madrid leaves summer time on 25 October 2026: that day has 25 hours.
		expect(sameDay(at('2026-10-24T22:00:00Z'), at('2026-10-25T22:59:59Z'), 'Europe/Madrid')).toBe(
			true
		);
		expect(sameDay(at('2026-10-25T22:59:59Z'), at('2026-10-25T23:00:00Z'), 'Europe/Madrid')).toBe(
			false
		);
		expect(dayTime(at('2026-10-25T00:30:00Z'), now, 'Europe/Madrid')).toBe('25 Oct, 02:30');
		expect(dayTime(at('2026-10-25T01:30:00Z'), now, 'Europe/Madrid')).toBe('25 Oct, 02:30');
		// New York enters it on 8 March 2026: that day has 23 hours.
		expect(dayTime(at('2026-03-08T06:59:00Z'), now, 'America/New_York')).toBe('8 Mar, 01:59');
		expect(dayTime(at('2026-03-08T07:00:00Z'), now, 'America/New_York')).toBe('8 Mar, 03:00');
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

	it('calls yesterday and today by their names', () => {
		const label = (iso: string) => bucketLabel(at(iso), 3600, 3 * DAY_S, now, 'Europe/Madrid');
		expect(label('2026-12-22T09:00:00Z')).toBe('Yesterday 10:00');
		expect(label('2026-12-23T08:00:00Z')).toBe('Today 09:00');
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
			['Yesterday', rows[2]]
		]);
		expect(days('America/New_York')).toEqual([
			['Today', rows[0]],
			['Yesterday', rows[1], rows[2]]
		]);
		expect(days('Asia/Tokyo')).toEqual([['Today', ...rows]]);
		expect(byDay([], at, now, 'UTC')).toEqual([]);
	});
});
