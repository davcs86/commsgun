import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import { elements, textOf } from '../testing/html.js';
import type { FailReason } from '../types.js';
import ApiError from './ApiError.svelte';

const html = (reason: FailReason, over: Record<string, unknown> = {}) =>
	render(ApiError, { props: { reason, what: 'the messages', retryHref: '/messages', ...over } }).body;

describe('ApiError', () => {
	it.each(['unavailable', 'error'] as const)(
		'%s is an alert that names what is missing, with Try again to the same page',
		(reason) => {
			const body = html(reason, { retryHref: '/messages?range=7d&cursor=c1' });
			expect(textOf(body)).toBe("Couldn't load the messages. Try again in a moment. Try again");
			expect(elements(body, 'div')[0]).toMatchObject({ role: 'alert' });
			expect(elements(body, 'a')).toEqual([
				expect.objectContaining({ href: '/messages?range=7d&amp;cursor=c1' })
			]);
		}
	);

	it('a page the API refuses leads to the newest one: the same request would fail again', () => {
		const body = html('invalid', { newestHref: '/messages?range=7d' });
		expect(textOf(body)).toBe("Couldn't load the messages. Newest");
		expect(elements(body, 'a')).toEqual([expect.objectContaining({ href: '/messages?range=7d' })]);
		// Without another page to go to it is a failure like any other.
		expect(textOf(html('invalid'))).toContain('Try again');
	});

	it('a refusal of the person says what to ask for, and offers no action', () => {
		const body = html('forbidden');
		expect(textOf(body)).toBe(
			'Your account can sign in but cannot read messages. Ask an administrator for access.'
		);
		expect(elements(body, 'a')).toEqual([]);
		expect(textOf(html('forbidden', { cannot: 'send probes' }))).toContain(
			'but cannot send probes. Ask an administrator for access.'
		);
	});
});
