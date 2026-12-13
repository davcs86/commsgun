import type { Stats, Totals } from './types.js';

// Final outcomes only (`sent` overlaps them); the order keeps neighbours apart in lightness.
export const OUTCOMES = ['delivered', 'complained', 'bounced', 'failed', 'expired'] as const;
export type Outcome = (typeof OUTCOMES)[number];
export type Bucket = { t: number } & Record<Outcome, number>;

export const OUTCOME_LABELS: Record<Outcome, string> = {
	delivered: 'Delivered',
	complained: 'Complained',
	bounced: 'Bounced',
	failed: 'Failed',
	expired: 'Expired'
};

export function emptyText(totals: Totals): string | null {
	if (OUTCOMES.some((k) => totals[k] > 0)) return null;
	return totals.enqueued === 0 && totals.sent === 0
		? 'No messages in this range'
		: 'No outcomes yet in this range';
}

const MAX_BUCKETS = 1000;

// The response's from/to/bucketSeconds define the axis; missing points are zero buckets.
export function buckets(stats: Stats): Bucket[] {
	const from = Date.parse(stats.from);
	const to = Date.parse(stats.to);
	const step = stats.bucketSeconds * 1000;
	if (!Number.isFinite(from) || !Number.isFinite(to) || !(step > 0)) return [];
	const byTime = new Map(stats.series.map((p) => [Date.parse(p.t), p]));
	const out: Bucket[] = [];
	for (let t = from; t < to && out.length < MAX_BUCKETS; t += step) {
		const p = byTime.get(t);
		const row = { t } as Bucket;
		for (const k of OUTCOMES) row[k] = p?.[k] ?? 0;
		out.push(row);
	}
	return out;
}
