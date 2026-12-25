import { describe, expect, it } from 'vitest';
import {
	DEFAULT_RANGE,
	RANGES,
	activeFilters,
	listQuery,
	messagesHref,
	parseFilters,
	rangeText,
	rangeTooLong,
	toSearchParams,
	type Filters
} from './filters.js';

const now = new Date('2026-11-13T12:00:00.000Z');
const parse = (qs: string) => parseFilters(new URLSearchParams(qs), now);
const DAY_S = 86400;

describe('parseFilters', () => {
	it('defaults to the last hour when the URL is empty', () => {
		const f = parse('');
		expect(f.range).toBe('1h');
		expect(DEFAULT_RANGE).toBe('1h');
		expect(f.to.getTime()).toBe(now.getTime());
		expect(f.from.getTime()).toBe(now.getTime() - 3600_000);
	});

	it.each([
		['1h', 3600],
		['3h', 3 * 3600],
		['6h', 6 * 3600],
		['12h', 12 * 3600],
		['24h', DAY_S],
		['3d', 3 * DAY_S],
		['7d', 7 * DAY_S],
		['14d', 14 * DAY_S],
		['30d', 30 * DAY_S]
	])('range %s resolves to the right span', (range, seconds) => {
		const f = parse(`range=${range}`);
		expect(f.range).toBe(range);
		expect((f.to.getTime() - f.from.getTime()) / 1000).toBe(seconds);
		expect(f.to.getTime()).toBe(now.getTime());
	});

	it('offers exactly the nine quick ranges', () => {
		expect([...RANGES]).toEqual(['1h', '3h', '6h', '12h', '24h', '3d', '7d', '14d', '30d']);
	});

	it('resolves 3d to 259200s and 30d to 2592000s', () => {
		expect((parse('range=3d').to.getTime() - parse('range=3d').from.getTime()) / 1000).toBe(259200);
		expect((parse('range=30d').to.getTime() - parse('range=30d').from.getTime()) / 1000).toBe(
			2592000
		);
	});

	it('falls back to 1h for range=bogus', () => {
		const f = parse('range=bogus');
		expect(f.range).toBe('1h');
		expect(f.from.getTime()).toBe(now.getTime() - 3600_000);
	});

	it.each([
		'from=2026-11-13T10:00:00Z&to=2026-11-13T09:00:00Z',
		'from=2026-11-13T10:00:00Z&to=2026-11-13T10:00:00Z',
		'from=nope&to=2026-11-13T10:00:00Z',
		'from=2026-11-13T10:00:00Z&to=nope',
		'from=2026-11-13T10:00:00Z',
		'from=&to='
	])('falls back to 1h when the custom range is invalid: %s', (qs) => {
		const f = parse(qs);
		expect(f.range).toBe('1h');
		expect(f.to.getTime()).toBe(now.getTime());
	});

	it('treats years outside 1970..9999 as invalid', () => {
		for (const qs of [
			`from=2026-11-12T00:00:00Z&to=${encodeURIComponent('+275760-09-13T00:00:00Z')}`,
			'from=1969-12-31T00:00:00Z&to=2026-11-12T00:00:00Z'
		]) {
			const f = parse(qs);
			expect(f.range).toBe('1h');
			expect(f.to.getTime()).toBe(now.getTime());
		}
	});

	it('parses a valid custom range', () => {
		const f = parse('from=2026-11-12T00:00:00Z&to=2026-11-12T06:00:00Z');
		expect(f.range).toBe('custom');
		expect(f.from.toISOString()).toBe('2026-11-12T00:00:00.000Z');
		expect(f.to.toISOString()).toBe('2026-11-12T06:00:00.000Z');
	});

	it('reads zone-less datetime-local values as UTC whatever the server zone', () => {
		const saved = process.env.TZ;
		process.env.TZ = 'America/Mexico_City';
		try {
			const f = parse('from=2026-11-12T00:00&to=2026-11-12T06:30:15');
			expect(f.range).toBe('custom');
			expect(f.from.toISOString()).toBe('2026-11-12T00:00:00.000Z');
			expect(f.to.toISOString()).toBe('2026-11-12T06:30:15.000Z');
		} finally {
			if (saved === undefined) delete process.env.TZ;
			else process.env.TZ = saved;
		}
	});

	it("clamps a custom range longer than the API's 31 days to 31 days ending at `to`", () => {
		const f = parse('from=2026-01-01T00:00:00Z&to=2026-11-01T00:00:00Z');
		expect(f.range).toBe('custom');
		expect(f.to.toISOString()).toBe('2026-11-01T00:00:00.000Z');
		expect(f.to.getTime() - f.from.getTime()).toBe(31 * DAY_S * 1000);
		// The whole days that the API counted for 30 days and some minutes.
		const counted = parse('from=2026-10-01T00:00:00Z&to=2026-11-01T00:00:00Z');
		expect(counted.from.toISOString()).toBe('2026-10-01T00:00:00.000Z');
	});

	it('drops channel/state values outside the known sets', () => {
		const f = parse('channel=push&state=lost');
		expect(f.channel).toBeUndefined();
		expect(f.state).toBeUndefined();
		const ok = parse('channel=sms&state=bounced');
		expect(ok.channel).toBe('sms');
		expect(ok.state).toBe('bounced');
	});

	it('trims and truncates text filters to 200 UTF-8 bytes; empty means unset', () => {
		const f = parse(
			`app=${encodeURIComponent('  ' + 'a'.repeat(250) + '  ')}&sender=%20%20&recipient=${'r'.repeat(200)}x`
		);
		expect(f.app).toBe('a'.repeat(200));
		expect(f.sender).toBeUndefined();
		expect(f.recipient).toBe('r'.repeat(200));
	});

	it('truncates CJK and emoji text on a code point boundary within 200 bytes', () => {
		const bytes = (s: string) => new TextEncoder().encode(s).length;
		const cjk = parse(`recipient=${encodeURIComponent('漢'.repeat(100))}`).recipient ?? '';
		expect(cjk).toBe('漢'.repeat(66));
		expect(bytes(cjk)).toBe(198);
		const emoji = parse(`sender=${encodeURIComponent('a' + '😀'.repeat(60))}`).sender ?? '';
		expect(emoji).toBe('a' + '😀'.repeat(49));
		expect(bytes(emoji)).toBe(197);
		expect(emoji.endsWith('\ud83d')).toBe(false);
	});
});

describe('toSearchParams', () => {
	it('a quick range serialises as ?range= only, so a bookmarked view stays relative', () => {
		const qs = toSearchParams(parse('range=6h'));
		expect(qs.get('range')).toBe('6h');
		expect(qs.has('from')).toBe(false);
		expect(qs.has('to')).toBe(false);
	});

	it('a custom range serialises as ISO UTC from/to without range', () => {
		const qs = toSearchParams(parse('from=2026-11-12T00:00:00Z&to=2026-11-12T06:00:00Z'));
		expect(qs.get('from')).toBe('2026-11-12T00:00:00.000Z');
		expect(qs.get('to')).toBe('2026-11-12T06:00:00.000Z');
		expect(qs.has('range')).toBe(false);
	});

	it('round-trips every field through toSearchParams/parseFilters', () => {
		const full: Filters = {
			range: 'custom',
			from: new Date('2026-11-10T01:02:03.000Z'),
			to: new Date('2026-11-12T04:05:06.000Z'),
			channel: 'email',
			app: 'xstockstrat',
			state: 'failed',
			errorType: 'timeout',
			sender: 'noreply@example.test',
			recipient: 'a+b@example.test'
		};
		expect(parseFilters(toSearchParams(full), now)).toEqual(full);
		const quick = parse('range=7d&channel=sms&app=x&state=sent&error_type=e&sender=s&recipient=r');
		expect(parseFilters(toSearchParams(quick), now)).toEqual(quick);
	});

	it('uses the URL parameter names', () => {
		const qs = toSearchParams(parse('error_type=boom&sender=s'));
		expect(qs.get('error_type')).toBe('boom');
		expect(qs.get('sender')).toBe('s');
	});
});

describe('activeFilters', () => {
	it('names each filter that is set by its URL parameter, without the range', () => {
		expect(activeFilters(parse('range=7d'))).toEqual([]);
		expect(activeFilters(parse('range=7d&channel=sms&app=x&error_type=timeout&recipient=r'))).toEqual(
			[
				['channel', 'sms'],
				['app', 'x'],
				['error_type', 'timeout'],
				['recipient', 'r']
			]
		);
	});
});

describe('rangeText', () => {
	it.each([
		['1h', 'Last hour'],
		['3h', 'Last 3 hours'],
		['24h', 'Last 24 hours'],
		['3d', 'Last 3 days'],
		['30d', 'Last 30 days']
	])('names the quick range %s "%s"', (range, text) => {
		expect(rangeText(parse(`range=${range}`), now, 'UTC')).toBe(text);
	});

	it('names both ends of a custom range in the zone given', () => {
		const f = parse('from=2026-01-05T00:00:00Z&to=2026-01-06T00:00:00Z');
		expect(rangeText(f, now, 'Europe/Madrid')).toBe('5 Jan, 01:00 to 6 Jan, 01:00');
		expect(rangeText(f, now, 'America/New_York')).toBe('4 Jan, 19:00 to 5 Jan, 19:00');
		expect(rangeText(f, now, 'Asia/Tokyo')).toBe('5 Jan, 09:00 to 6 Jan, 09:00');
	});

	it('names the day once when a custom range stays within it', () => {
		const f = parse('from=2026-01-05T00:00:00Z&to=2026-01-05T06:00:00Z');
		expect(rangeText(f, now, 'UTC')).toBe('5 Jan, 00:00 to 06:00');
		expect(rangeText(f, now, 'America/New_York')).toBe('4 Jan, 19:00 to 5 Jan, 01:00');
	});

	it('names the nearest days in words, and today only after another day', () => {
		const text = (from: string, to: string) =>
			rangeText(parse(`from=${from}&to=${to}`), new Date('2026-01-07T12:00:00Z'), 'UTC');
		expect(text('2026-01-07T09:00:00Z', '2026-01-07T10:00:00Z')).toBe('09:00 to 10:00');
		expect(text('2026-01-06T09:00:00Z', '2026-01-06T10:00:00Z')).toBe('Yesterday 09:00 to 10:00');
		expect(text('2026-01-06T09:00:00Z', '2026-01-07T10:00:00Z')).toBe(
			'Yesterday 09:00 to today 10:00'
		);
		expect(text('2026-01-04T09:00:00Z', '2026-01-06T10:00:00Z')).toBe(
			'4 Jan, 09:00 to yesterday 10:00'
		);
	});
});

describe('rangeTooLong', () => {
	it('lets 30 calendar days through, also those that end daylight saving time', () => {
		const long = (from: string, to: string) => rangeTooLong(new Date(from), new Date(to));
		expect(long('2026-11-01T10:00:00Z', '2026-12-01T10:00:00Z')).toBe(false);
		// 25 September, 10:00 to 25 October, 10:00 in Madrid is 30 days and an hour.
		expect(long('2026-09-25T08:00:00Z', '2026-10-25T09:00:00Z')).toBe(false);
		expect(long('2026-09-25T08:00:00Z', '2026-10-25T09:01:00Z')).toBe(true);
		expect(parse('from=2026-09-25T08:00:00Z&to=2026-10-25T09:00:00Z').from.toISOString()).toBe(
			'2026-09-25T08:00:00.000Z'
		);
	});
});

describe('the way back to the list', () => {
	const list = (qs: string) => listQuery(new URLSearchParams(qs));

	it('carries every filter of the list and its page, in the order the list writes them', () => {
		const qs =
			'range=30d&channel=email&state=failed&app=trackstand&error_type=timeout&sender=a%40x.test&recipient=b%40x.test&cursor=c1';
		expect(list(qs)).toBe(qs);
		expect(`${toSearchParams(parse(qs))}&cursor=c1`).toBe(qs);
		expect(messagesHref(qs)).toBe(`/messages?${qs}`);
		const custom = 'from=2026-01-05T00%3A00%3A00.000Z&to=2026-01-06T00%3A00%3A00.000Z';
		expect(messagesHref(custom)).toBe(`/messages?${custom}`);
	});

	it('is the plain list without one', () => {
		expect(messagesHref(null)).toBe('/messages');
		expect(messagesHref('')).toBe('/messages');
	});

	it.each([
		'https://evil.example/',
		'//evil.example/?range=1h',
		'/\\evil.example',
		'javascript:alert(1)',
		'#@evil.example',
		'../../evil',
		'next=https%3A%2F%2Fevil.example&list=x&redirect=//evil.example',
		'%0d%0aLocation:%20https://evil.example'
	])('never leads anywhere but /messages: %s', (hostile) => {
		const href = messagesHref(hostile);
		const url = new URL(href, 'https://commsgun.test/messages/m1');
		expect(url.origin).toBe('https://commsgun.test');
		expect(url.pathname).toBe('/messages');
		expect(url.hash).toBe('');
		expect(href).not.toContain('evil.example/');
		expect(href).not.toContain('redirect');
	});

	it('keeps a hostile value inside its own parameter', () => {
		const href = messagesHref('app=x%26state%3Dsent%23y&cursor=%2F%2Fevil.example');
		const url = new URL(href, 'https://commsgun.test');
		expect(url.pathname).toBe('/messages');
		expect([...url.searchParams]).toEqual([
			['app', 'x&state=sent#y'],
			['cursor', '//evil.example']
		]);
	});
});
