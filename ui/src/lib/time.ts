import { DAY_SECONDS } from './constants.js';

// Everywhere here timeZone undefined means the runtime's zone (the browser's).
const part = (d: Date, type: string, options: Intl.DateTimeFormatOptions) =>
	new Intl.DateTimeFormat('en-US', options).formatToParts(d).find((p) => p.type === type)?.value ??
	'';

export function clock(d: Date, timeZone?: string, seconds = false): string {
	return new Intl.DateTimeFormat('en-US', {
		timeZone,
		hour: '2-digit',
		minute: '2-digit',
		second: seconds ? '2-digit' : undefined,
		hourCycle: 'h23'
	}).format(d);
}

/** The day as "22 Dec", with its year only when that is not the current one. */
export function dayLabel(d: Date, now: Date, timeZone?: string): string {
	const year = part(d, 'year', { timeZone, year: 'numeric' });
	const day = `${part(d, 'day', { timeZone, day: 'numeric' })} ${part(d, 'month', { timeZone, month: 'short' })}`;
	return year === part(now, 'year', { timeZone, year: 'numeric' }) ? day : `${day} ${year}`;
}

export function sameDay(a: Date, b: Date, timeZone?: string): boolean {
	const day = new Intl.DateTimeFormat('en-US', { timeZone, dateStyle: 'short' });
	return day.format(a) === day.format(b);
}

export const dayTime = (d: Date, now: Date, timeZone?: string) =>
	`${dayLabel(d, now, timeZone)}, ${clock(d, timeZone)}`;

/** The clock time, with the day before it only when it is not today. */
export const shortTime = (d: Date, now: Date, timeZone?: string) =>
	sameDay(d, now, timeZone) ? clock(d, timeZone) : dayTime(d, now, timeZone);

/** The same inside a sentence: "at 10:24", or "24 Dec, 01:00". */
export const when = (d: Date, now: Date, timeZone?: string) =>
	`${sameDay(d, now, timeZone) ? 'at ' : ''}${shortTime(d, now, timeZone)}`;

/** Instants in their order with seconds, the day before the first one and wherever it changes. */
export const stamps = (dates: Date[], now: Date, timeZone?: string): string[] =>
	dates.map((d, i) => {
		const time = clock(d, timeZone, true);
		return i > 0 && sameDay(dates[i - 1], d, timeZone)
			? time
			: `${dayLabel(d, now, timeZone)}, ${time}`;
	});

export const dayHeading = (d: Date, now: Date, timeZone?: string) =>
	sameDay(d, now, timeZone) ? 'Today' : dayLabel(d, now, timeZone);

/** A bar's time on the chart's axis. The API's day buckets are UTC days, whatever the zone. */
export function bucketLabel(
	d: Date,
	bucketSeconds: number,
	rangeSeconds: number,
	now: Date,
	timeZone?: string
): string {
	if (bucketSeconds >= DAY_SECONDS) return dayLabel(d, now, 'UTC');
	return rangeSeconds > DAY_SECONDS ? dayTime(d, now, timeZone) : clock(d, timeZone);
}

/** What one bar stands for: "minute", "15 minutes", "day". */
export function barText(bucketSeconds: number): string {
	const [size, unit] =
		bucketSeconds % DAY_SECONDS === 0
			? [DAY_SECONDS, 'day']
			: bucketSeconds % 3600 === 0
				? [3600, 'hour']
				: [60, 'minute'];
	const n = bucketSeconds / size;
	return n === 1 ? unit : `${n} ${unit}s`;
}

/** items in their order, split under a heading wherever the day changes. */
export function byDay<T>(
	items: readonly T[],
	time: (item: T) => Date,
	now: Date,
	timeZone?: string
): { day: string; items: T[] }[] {
	const out: { day: string; items: T[] }[] = [];
	for (const item of items) {
		const day = dayHeading(time(item), now, timeZone);
		const last = out.at(-1);
		if (last?.day === day) last.items.push(item);
		else out.push({ day, items: [item] });
	}
	return out;
}

/** The zone's name without its offset, which can change within one list. */
export function zoneName(timeZone?: string): string {
	const options = { timeZone, timeZoneName: 'longGeneric' } as const;
	if (new Intl.DateTimeFormat('en-US', options).resolvedOptions().timeZone === 'UTC') return 'UTC';
	return part(new Date(), 'timeZoneName', options);
}
