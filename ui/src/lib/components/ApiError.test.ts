import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import { elements, textOf } from '../testing/html.js';
import type { FailReason } from '../types.js';
import ApiError from './ApiError.svelte';

const html = (reason: FailReason, retryHref?: string) =>
	render(ApiError, { props: { reason, retryHref } }).body;

describe('ApiError', () => {
	it('an outage is an alert that says the API is not responding, with Retry to the same page', () => {
		const body = html('unavailable', '/messages?range=7d&cursor=c1');
		expect(textOf(body)).toBe('The delivery API is not responding Retry');
		expect(elements(body, 'div')[0]).toMatchObject({ role: 'alert' });
		expect(elements(body, 'a')).toEqual([
			expect.objectContaining({ href: '/messages?range=7d&amp;cursor=c1' })
		]);
	});

	it('an API error says so; a refusal of the person offers no Retry', () => {
		expect(textOf(html('error', '/'))).toBe('The delivery API returned an error Retry');
		const body = html('forbidden', '/');
		expect(textOf(body)).toBe('Your roles do not allow this');
		expect(elements(body, 'a')).toEqual([]);
	});
});
