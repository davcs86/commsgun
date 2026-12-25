import { clock, dayHeading, dayLabel, when } from '@hom3lab/tenant-kit-ui';
import { DAY_SECONDS } from './constants.js';

export const sameDay = (a: Date, b: Date, zone: string) => dayHeading(a, b, zone) === 'Today';

/** A time with its day, today's too, and with its clock however long ago: "Today 09:37", "22 Dec, 09:37". */
export function dayTime(d: Date, now: Date, zone: string, seconds = false): string {
	const time = clock(d, zone, seconds);
	const day = dayHeading(d, now, zone);
	return day === 'Today' || day === 'Yesterday'
		? `${day} ${time}`
		: `${dayLabel(d, now, zone)}, ${time}`;
}

/** Times in a row, each with its day where that is not the day of the one before it; before the first is today. */
export const stamps = (dates: Date[], now: Date, zone: string, seconds = true): string[] =>
	dates.map((d, i) =>
		sameDay(d, dates[i - 1] ?? now, zone) ? clock(d, zone, seconds) : dayTime(d, now, zone, seconds)
	);

/** A time that does not begin its sentence. */
export const inSentence = (time: string) =>
	time.replace(/^(Today|Yesterday)\b/, (day) => day.toLowerCase());

/** The kit's form of a time, inside a sentence: "updated 09:37", "updated yesterday 09:37". */
export const shortTime = (d: Date, now: Date, zone: string) => inSentence(when(d, now, zone));

/** The same after a verb: "Failed at 10:24", "Failed yesterday 10:24", "Failed 24 Dec, 01:00". */
export const atTime = (d: Date, now: Date, zone: string) =>
	`${sameDay(d, now, zone) ? 'at ' : ''}${shortTime(d, now, zone)}`;

/** A bar's time on the chart's axis. The API's day buckets are UTC days, whatever the zone. */
export function bucketLabel(
	d: Date,
	bucketSeconds: number,
	rangeSeconds: number,
	now: Date,
	zone: string
): string {
	if (bucketSeconds >= DAY_SECONDS) return dayLabel(d, now, 'UTC');
	return rangeSeconds > DAY_SECONDS ? dayTime(d, now, zone) : clock(d, zone);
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
	zone: string
): { day: string; items: T[] }[] {
	const out: { day: string; items: T[] }[] = [];
	for (const item of items) {
		const day = dayHeading(time(item), now, zone);
		const last = out.at(-1);
		if (last?.day === day) last.items.push(item);
		else out.push({ day, items: [item] });
	}
	return out;
}

/** The zone's name without its offset, which can change within one list. */
export function zoneName(timeZone: string): string {
	const format = new Intl.DateTimeFormat('en-US', { timeZone, timeZoneName: 'longGeneric' });
	if (format.resolvedOptions().timeZone === 'UTC') return 'UTC';
	return format.formatToParts(new Date()).find((p) => p.type === 'timeZoneName')?.value ?? '';
}
