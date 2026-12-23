import {
	API_MAX_RANGE_MS,
	DAYLIGHT_SAVING_MS,
	MAX_CUSTOM_RANGE_MS,
	RANGE_SECONDS,
	TEXT_FILTER_MAX_BYTES
} from './constants.js';
import { clock, dayTime, sameDay } from './time.js';
import { CHANNELS, STATES, type Channel, type State } from './types.js';

export const RANGES = ['1h', '3h', '6h', '12h', '24h', '3d', '7d', '14d', '30d'] as const;
export type RangeKey = (typeof RANGES)[number];
const MIN_YEAR = 1970;
const MAX_YEAR = 9999;
const ZONELESS_DATETIME = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(:\d{2}(\.\d+)?)?$/;

export const DEFAULT_RANGE: RangeKey = '1h';

export { CHANNELS, STATES };

export type Filters = {
	range: RangeKey | 'custom';
	from: Date;
	to: Date;
	channel?: Channel;
	app?: string;
	state?: State;
	errorType?: string;
	sender?: string;
	recipient?: string;
};

const TEXT_FIELDS = [
	['app', 'app'],
	['errorType', 'error_type'],
	['sender', 'sender'],
	['recipient', 'recipient']
] as const;

const utf8Length = (codePoint: number) =>
	codePoint < 0x80 ? 1 : codePoint < 0x800 ? 2 : codePoint < 0x10000 ? 3 : 4;

// The API rejects filters over 200 UTF-8 bytes, so cut on a code point boundary at that size.
function truncateUtf8(value: string, maxBytes: number): string {
	let bytes = 0;
	let end = 0;
	for (const ch of value) {
		bytes += utf8Length(ch.codePointAt(0) ?? 0);
		if (bytes > maxBytes) break;
		end += ch.length;
	}
	return value.slice(0, end);
}

function text(value: string | null): string | undefined {
	const t = truncateUtf8((value ?? '').trim(), TEXT_FILTER_MAX_BYTES);
	return t === '' ? undefined : t;
}

function instant(value: string | null): Date | undefined {
	if (!value) return undefined;
	const d = new Date(ZONELESS_DATETIME.test(value) ? `${value}Z` : value);
	if (Number.isNaN(d.getTime())) return undefined;
	const year = d.getUTCFullYear();
	return year < MIN_YEAR || year > MAX_YEAR ? undefined : d;
}

function quick(range: RangeKey, now: Date): Pick<Filters, 'range' | 'from' | 'to'> {
	return { range, from: new Date(now.getTime() - RANGE_SECONDS[range] * 1000), to: new Date(now) };
}

function resolveRange(url: URLSearchParams, now: Date): Pick<Filters, 'range' | 'from' | 'to'> {
	const range = url.get('range');
	if (range && (RANGES as readonly string[]).includes(range)) return quick(range as RangeKey, now);
	const from = instant(url.get('from'));
	const to = instant(url.get('to'));
	if (!from || !to || from.getTime() >= to.getTime()) return quick(DEFAULT_RANGE, now);
	const earliest = to.getTime() - API_MAX_RANGE_MS;
	return { range: 'custom', from: new Date(Math.max(from.getTime(), earliest)), to };
}

/** Whether the form refuses the range; one from an address is cut only at what the API takes. */
export const rangeTooLong = (from: Date, to: Date) =>
	to.getTime() - from.getTime() > MAX_CUSTOM_RANGE_MS + DAYLIGHT_SAVING_MS;

export function parseFilters(url: URLSearchParams, now: Date): Filters {
	const f: Filters = resolveRange(url, now);
	const channel = url.get('channel');
	if (channel && (CHANNELS as readonly string[]).includes(channel)) f.channel = channel as Channel;
	const state = url.get('state');
	if (state && (STATES as readonly string[]).includes(state)) f.state = state as State;
	for (const [key, param] of TEXT_FIELDS) {
		const v = text(url.get(param));
		if (v !== undefined) f[key] = v;
	}
	return f;
}

function filterParams(f: Filters, out: URLSearchParams): URLSearchParams {
	if (f.channel) out.set('channel', f.channel);
	if (f.state) out.set('state', f.state);
	for (const [key, param] of TEXT_FIELDS) {
		const v = f[key];
		if (v) out.set(param, v);
	}
	return out;
}

export function toSearchParams(f: Filters): URLSearchParams {
	const out = new URLSearchParams();
	if (f.range === 'custom') {
		out.set('from', f.from.toISOString());
		out.set('to', f.to.toISOString());
	} else {
		out.set('range', f.range);
	}
	return filterParams(f, out);
}

/** The filters that are set besides the range, by their URL parameters. */
export const activeFilters = (f: Filters): [string, string][] => [
	...filterParams(f, new URLSearchParams())
];

export const QUICK_RANGE_TEXT: Record<RangeKey, string> = {
	'1h': 'hour',
	'3h': '3 hours',
	'6h': '6 hours',
	'12h': '12 hours',
	'24h': '24 hours',
	'3d': '3 days',
	'7d': '7 days',
	'14d': '14 days',
	'30d': '30 days'
};

/** The range in words: "Last hour", or both ends of a custom one, in timeZone (undefined: the runtime's). */
export function rangeText(f: Filters, now: Date, timeZone?: string): string {
	if (f.range !== 'custom') return `Last ${QUICK_RANGE_TEXT[f.range]}`;
	const to = sameDay(f.from, f.to, timeZone)
		? clock(f.to, timeZone)
		: dayTime(f.to, now, timeZone);
	return `${dayTime(f.from, now, timeZone)} to ${to}`;
}

const LIST_PARAMS = [
	'range',
	'from',
	'to',
	'channel',
	'state',
	'app',
	'error_type',
	'sender',
	'recipient',
	'cursor'
];

/** The part of a list's query that a message's link carries, so its page can lead back to the same list. */
export function listQuery(url: Pick<URLSearchParams, 'get'>): string {
	const out = new URLSearchParams();
	for (const param of LIST_PARAMS) {
		const value = url.get(param);
		if (value) out.set(param, value);
	}
	return out.toString();
}

/** The list a message was opened from. The value comes from the address, so only known parameters are taken. */
export function messagesHref(list: string | null): string {
	const query = listQuery(new URLSearchParams(list ?? ''));
	return query ? `/messages?${query}` : '/messages';
}
