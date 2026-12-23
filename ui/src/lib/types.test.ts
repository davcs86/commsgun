import { describe, expect, it } from 'vitest';
import { STATES, errorLabel, stateLabel } from './types.js';

describe('the names people read', () => {
	it('gives every state its word with a capital', () => {
		expect(STATES.map(stateLabel)).toEqual([
			'Queued',
			'Sending',
			'Sent',
			'Delivered',
			'Bounced',
			'Complained',
			'Failed',
			'Expired'
		]);
	});

	// Every error type of api/internal/provider and the store, as the breakdown and the filter list them.
	it.each([
		['timeout', 'Timed out'],
		['network', 'Network error'],
		['provider_unavailable', 'Provider unavailable'],
		['provider_rejected', 'Refused by the provider'],
		['invalid_recipient', 'Invalid address'],
		['sender_not_verified', 'Sender not verified'],
		['auth', 'API key refused'],
		['unknown', 'Unknown error'],
		['bounced', 'Bounced'],
		['complained', 'Complained'],
		['expired', 'Expired']
	])('names the error type %s "%s"', (code, label) => {
		expect(errorLabel(code)).toBe(label);
	});

	it('shows a code it does not know as it is, whatever it spells', () => {
		expect(errorLabel('new_code')).toBe('new_code');
		expect(errorLabel('constructor')).toBe('constructor');
		expect(stateLabel('toString')).toBe('toString');
	});
});
