import { timestampDate, type Timestamp } from '@bufbuild/protobuf/wkt';
import { refusalOf, toHttpError } from '@hom3lab/tenant-kit-server';
import type { RequestEvent } from '@sveltejs/kit';
import {
	CommsgunService,
	type Attempt as AttemptMsg,
	type GetFacetsResponse,
	type GetOverviewResponse,
	type GetStatsResponse,
	type DayUsage,
	type ListProbesResponse,
	type ListProvidersResponse,
	type Message as MessageMsg,
	type Totals as TotalsMsg
} from '../gen/commsgun/v1/commsgun_pb.js';
import type { ProbeRefusal } from '../probe.js';
import {
	CHANNELS,
	type Attempt,
	type Count,
	type Facets,
	type FailReason,
	type Message,
	type Overview,
	type ProbeOptions,
	type Providers,
	type Section,
	type Stats,
	type Totals,
	type WindowUsage
} from '../types.js';
import { server } from './api.js';

/** The admin RPCs, called with the signed-in person's session. */
export const commsgun = (event: RequestEvent) =>
	server().api.forRequest(event).service(CommsgunService);

const iso = (t: Timestamp | undefined) => (t ? timestampDate(t).toISOString() : null);
const num = (n: bigint | undefined) => (n === undefined ? 0 : Number(n));

const REASONS: Record<number, FailReason> = {
	400: 'invalid',
	403: 'forbidden',
	404: 'not_found',
	503: 'unavailable',
	504: 'unavailable'
};

// One fixed-shape line per failure: the method and status, never the request or the API's message.
function logFailure(rpc: string, status: number) {
	console.error(JSON.stringify({ level: 'error', msg: 'admin api call failed', rpc, status }));
}

/** A call's answer as data, so one failed section never blanks the page (UI-03). */
export async function section<R, T>(
	rpc: string,
	call: Promise<R>,
	map: (res: R) => T
): Promise<Section<T>> {
	try {
		return { ok: true, data: map(await call) };
	} catch (err) {
		const status = toHttpError(err).status;
		const reason = REASONS[status] ?? 'error';
		if (reason !== 'forbidden' && reason !== 'not_found') logFailure(rpc, status);
		return { ok: false, reason };
	}
}

/** A failed SendProbe as the probe's outcome mapping reads it. */
export function probeRefusal(err: unknown): ProbeRefusal {
	const r = refusalOf(err);
	const { status } = toHttpError(err);
	const { isWireError, cause } = err as { isWireError?: boolean; cause?: unknown };
	return {
		status,
		// Neither the API's own refusal nor a connection that was never made, which the kit answers with 503.
		unanswered: !isWireError && !(status === 503 && cause),
		name: r?.name,
		field: r?.field,
		quota: r?.quota,
		retryAfterSeconds: r?.retryAfterSeconds
	};
}

const COUNTED = [
	'enqueued',
	'sent',
	'delivered',
	'bounced',
	'complained',
	'failed',
	'expired',
	'retries'
] as const;

function counted(
	p: Record<(typeof COUNTED)[number], bigint> | undefined
): Omit<Totals, 'queuedNow'> {
	return Object.fromEntries(COUNTED.map((k) => [k, num(p?.[k])])) as Omit<Totals, 'queuedNow'>;
}

const totals = (t: TotalsMsg | undefined): Totals => ({
	...counted(t),
	queuedNow: num(t?.queuedNow)
});

const counts = (cs: { key: string; count: bigint }[]): Count[] =>
	cs.map(({ key, count }) => ({ key, count: Number(count) }));

export function stats(res: GetStatsResponse): Stats {
	return {
		from: iso(res.from) ?? '',
		to: iso(res.to) ?? '',
		bucketSeconds: num(res.bucketSeconds),
		totals: totals(res.totals),
		series: res.series.map((p) => ({ t: iso(p.t) ?? '', ...counted(p) })),
		byErrorType: counts(res.byErrorType),
		byApp: counts(res.byApp)
	};
}

export function message(m: MessageMsg): Message {
	return {
		id: m.id,
		requestId: m.requestId,
		app: m.app,
		channel: m.channel,
		recipient: m.recipient,
		sender: m.sender,
		state: m.state,
		holdReason: m.holdReason ?? null,
		attempts: num(m.attempts),
		errorType: m.errorType ?? null,
		provider: m.provider ?? null,
		providerLabel: m.providerLabel ?? null,
		providerMessageId: m.providerMessageId ?? null,
		bodyBytes: num(m.bodyBytes),
		createdAt: iso(m.createdAt),
		sentAt: iso(m.sentAt),
		finalAt: iso(m.finalAt),
		expiresAt: iso(m.expiresAt),
		nextAttemptAt: iso(m.nextAttemptAt),
		sourceIp: m.sourceIp
	};
}

export const attempt = (a: AttemptMsg): Attempt => ({
	n: num(a.n),
	startedAt: iso(a.startedAt),
	durationMs: num(a.durationMs),
	outcome: a.outcome,
	errorType: a.errorType ?? null,
	providerStatus: a.providerStatus === undefined ? null : Number(a.providerStatus),
	providerError: a.providerError ?? null,
	message: a.message,
	providerLabel: a.providerLabel ?? null
});

export const facets = (res: GetFacetsResponse): Facets => ({
	apps: res.apps,
	errorTypes: res.errorTypes
});

const windowUsage = (w: DayUsage | undefined): WindowUsage => ({
	used: num(w?.used),
	limit: num(w?.limit),
	resetsAt: iso(w?.resetsAt)
});

export const overview = (res: GetOverviewResponse): Overview => ({
	providers: res.providers.map((p) => ({
		channel: p.channel,
		id: p.id,
		name: p.name ?? null,
		label: p.label,
		enabled: p.enabled,
		minute: { used: num(p.minute?.used), limit: num(p.minute?.limit) },
		day: windowUsage(p.day),
		month: windowUsage(p.month),
		pausedUntil: iso(p.pausedUntil),
		pauseReason: p.pauseReason ?? null,
		held: num(p.held)
	}))
});

export const probeOptions = (res: ListProbesResponse): ProbeOptions => ({
	app: res.app,
	available: res.available,
	channels: res.channels.flatMap((c) => {
		const channel = CHANNELS.find((k) => k === c.channel);
		if (!channel) return [];
		const { enabled, providerLabels } = c;
		return [
			{ channel, enabled, provider: c.provider ?? null, providerLabels, sender: c.sender ?? null }
		];
	})
});

export const providers = (res: ListProvidersResponse): Providers => ({
	providers: res.providers.map((p) => ({
		channel: p.channel,
		id: p.id,
		type: p.type,
		label: p.label,
		domain: p.domain,
		region: p.region,
		perMinute: num(p.perMinute),
		perDay: num(p.perDay),
		perMonth: num(p.perMonth),
		enabled: p.enabled,
		usable: p.usable
	})),
	types: res.types.map(({ name, label, channels, needsCredential, needsDomain }) => ({
		name,
		label,
		channels,
		needsCredential,
		needsDomain
	})),
	defaultPerMinute: num(res.defaultPerMinute)
});
