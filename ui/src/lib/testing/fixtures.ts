// Test data: records as the pages receive them from src/lib/server/commsgun.ts.
import type { Message, Provider, ProviderStatus, ProviderType } from '../types.js';

/** A failed email after two attempts; over replaces any field. */
export const message = (over: Partial<Message> = {}): Message => ({
	id: 'msg-0006',
	requestId: 'req-0006',
	app: 'homelab',
	channel: 'email',
	recipient: 'user5@example.com',
	sender: 'alerts@example.com',
	state: 'failed',
	holdReason: null,
	attempts: 2,
	errorType: 'timeout',
	provider: 'resend',
	providerLabel: 'Resend',
	providerMessageId: null,
	bodyBytes: 1234,
	createdAt: '2026-11-13T10:00:00.000Z',
	sentAt: null,
	finalAt: '2026-11-13T10:02:00.000Z',
	expiresAt: '2026-11-14T10:00:00.000Z',
	nextAttemptAt: null,
	sourceIp: '192.0.2.10',
	...over
});

/** Resend at 47 of its 100 messages a day; over replaces any field. */
export const providerStatus = (over: Partial<ProviderStatus> = {}): ProviderStatus => ({
	channel: 'email',
	id: 'resend',
	name: 'resend',
	label: 'Resend',
	enabled: true,
	minute: { used: 3, limit: 10 },
	day: { used: 47, limit: 100, resetsAt: '2026-11-14T00:00:00.000Z' },
	month: { used: 412, limit: 0, resetsAt: '2026-12-01T00:00:00.000Z' },
	pausedUntil: null,
	pauseReason: null,
	held: 0,
	...over
});

/** The types the API offers, as its own Types() has them. */
export const providerTypes: ProviderType[] = [
	{
		name: 'resend',
		label: 'Resend',
		channels: ['email'],
		needsCredential: true,
		needsDomain: false
	},
	{
		name: 'mailgun',
		label: 'Mailgun',
		channels: ['email'],
		needsCredential: true,
		needsDomain: true
	},
	{
		name: 'fake',
		label: 'Fake',
		channels: ['email', 'sms'],
		needsCredential: false,
		needsDomain: false
	}
];

/** A Mailgun account at 100 messages a day and 3000 a month; over replaces any field. */
export const provider = (over: Partial<Provider> = {}): Provider => ({
	channel: 'email',
	id: 'mailgun-0a1b2c3d',
	type: 'mailgun',
	label: 'Mailgun EU',
	domain: 'mg.example.com',
	region: 'eu',
	perMinute: 60,
	perDay: 100,
	perMonth: 3000,
	enabled: true,
	usable: true,
	...over
});
