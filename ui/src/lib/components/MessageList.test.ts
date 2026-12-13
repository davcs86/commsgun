import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import { textOf } from '../testing/html.js';
import { message } from '../testing/fixtures.js';
import type { Message } from '../types.js';
import MessageList from './MessageList.svelte';

const html = (items: Message[]) => render(MessageList, { props: { items } }).body;

describe('MessageList', () => {
	it('a row shows state, channel, recipient, app, sender, attempts and the error type', () => {
		const text = textOf(html([message()]));
		expect(text).toContain('failed Email');
		expect(text).toContain(
			'user5@example.com homelab · from alerts@example.com · 2 attempts · timeout'
		);
	});

	it('hostile stored data is text: escaped, never markup', () => {
		const hostile = message({
			recipient: '<script>alert(1)</script>@x.io',
			sender: '"><img src=x onerror=alert(1)>',
			errorType: '<b>boom</b>'
		});
		const body = html([hostile]);
		expect(body).not.toContain('<script>');
		expect(body).not.toContain('<img');
		expect(body).not.toContain('<b>');
		expect(body).toContain('&lt;script>alert(1)&lt;/script>@x.io');
		expect(textOf(body)).toContain('· &lt;b>boom&lt;/b>');
	});
});
