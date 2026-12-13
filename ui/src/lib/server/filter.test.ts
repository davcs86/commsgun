import { timestampDate } from '@bufbuild/protobuf/wkt';
import { describe, expect, it } from 'vitest';
import { parseFilters } from '../filters.js';
import { toMessageFilter } from './filter.js';

const now = new Date('2026-11-13T12:00:00.000Z');

describe('toMessageFilter', () => {
	it('always sends from/to instants plus the set filters, never the range name', () => {
		const f = toMessageFilter(
			parseFilters(new URLSearchParams('range=1h&channel=email&error_type=timeout'), now)
		);
		expect(timestampDate(f.from).toISOString()).toBe('2026-11-13T11:00:00.000Z');
		expect(timestampDate(f.to).toISOString()).toBe('2026-11-13T12:00:00.000Z');
		expect(f).toMatchObject({ channel: 'email', errorType: 'timeout', app: '', state: '' });
		expect(f).not.toHaveProperty('range');
	});

	it('carries every text filter under its field name', () => {
		const f = toMessageFilter(
			parseFilters(new URLSearchParams('app=a&state=sent&sender=s&recipient=r'), now)
		);
		expect(f).toMatchObject({ app: 'a', state: 'sent', sender: 's', recipient: 'r' });
	});
});
