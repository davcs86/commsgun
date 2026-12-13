// Test data: records as the pages receive them from src/lib/server/commsgun.ts.
import type { Message } from '../types.js';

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
