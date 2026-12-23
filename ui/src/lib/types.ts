// The admin RPCs' answers as plain data for the pages: int64 as numbers, timestamps as ISO strings.
export const CHANNELS = ['email', 'sms'] as const;
export type Channel = (typeof CHANNELS)[number];
export const CHANNEL_LABELS: Record<Channel, string> = { email: 'Email', sms: 'SMS' };
export const channelLabel = (c: string) => labelOf(CHANNEL_LABELS, c);

export const STATES = [
	'queued',
	'sending',
	'sent',
	'delivered',
	'bounced',
	'complained',
	'failed',
	'expired'
] as const;
export type State = (typeof STATES)[number];
export const STATE_LABELS: Record<State, string> = {
	queued: 'Queued',
	sending: 'Sending',
	sent: 'Sent',
	delivered: 'Delivered',
	bounced: 'Bounced',
	complained: 'Complained',
	failed: 'Failed',
	expired: 'Expired'
};
export const stateLabel = (s: string) => labelOf(STATE_LABELS, s);

const ERROR_LABELS = {
	timeout: 'Timed out',
	network: 'Network error',
	provider_unavailable: 'Provider unavailable',
	provider_rejected: 'Refused by the provider',
	invalid_recipient: 'Invalid address',
	sender_not_verified: 'Sender not verified',
	auth: 'API key refused',
	unknown: 'Unknown error'
};
/** An error type's name; a message that bounced, drew a complaint or expired has its state as its error type. */
export const errorLabel = (e: string) => labelOf(ERROR_LABELS, stateLabel(e));

// A code without a label is shown as it is, also one that names a property of every object.
function labelOf(labels: Record<string, string>, code: string): string {
	return Object.hasOwn(labels, code) ? labels[code] : code;
}

export type Totals = {
	enqueued: number;
	sent: number;
	delivered: number;
	bounced: number;
	complained: number;
	failed: number;
	expired: number;
	retries: number;
	queuedNow: number;
};

export type SeriesPoint = Omit<Totals, 'queuedNow'> & { t: string };

export type Count = { key: string; count: number };

export type Stats = {
	from: string;
	to: string;
	bucketSeconds: number;
	totals: Totals;
	series: SeriesPoint[];
	byErrorType: Count[];
	byApp: Count[];
};

export type Message = {
	id: string;
	requestId: string;
	app: string;
	channel: string;
	recipient: string;
	sender: string;
	state: string;
	holdReason: string | null;
	attempts: number;
	errorType: string | null;
	provider: string | null;
	providerMessageId: string | null;
	bodyBytes: number;
	createdAt: string | null;
	sentAt: string | null;
	finalAt: string | null;
	expiresAt: string | null;
	nextAttemptAt: string | null;
	sourceIp: string;
};

export type Attempt = {
	n: number;
	startedAt: string | null;
	durationMs: number;
	outcome: string;
	errorType: string | null;
	providerStatus: number | null;
	providerError: string | null;
	message: string;
};

export type Facets = { apps: string[]; errorTypes: string[] };

export type ProviderStatus = {
	channel: string;
	name: string | null;
	minute: { used: number; limit: number };
	day: { used: number; limit: number; resetsAt: string | null };
	pausedUntil: string | null;
	pauseReason: string | null;
	held: number;
};

export type Overview = { providers: ProviderStatus[] };

export type ProbeChannel = {
	channel: Channel;
	enabled: boolean;
	provider: string | null;
	sender: string | null;
};
export type ProbeOptions = { app: string; available: boolean; channels: ProbeChannel[] };

/** Why a section could not load: the API refused the request or this person, has no such record, did not answer, failed. */
export type FailReason = 'invalid' | 'forbidden' | 'not_found' | 'unavailable' | 'error';
export type Section<T> = { ok: true; data: T } | { ok: false; reason: FailReason };
