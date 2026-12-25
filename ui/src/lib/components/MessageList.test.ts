import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import { elements, textOf } from '../testing/html.js';
import { message } from '../testing/fixtures.js';
import type { Message } from '../types.js';
import MessageList from './MessageList.svelte';

const now = new Date('2026-11-13T12:00:00Z');
const html = (items: Message[], list = '') =>
	render(MessageList, { props: { items, now, list } }).body;
/** The cards of a phone, and the table of a wider screen. */
const cards = (body: string) => body.slice(0, body.indexOf('<table'));
const table = (body: string) => body.slice(body.indexOf('<table'), body.indexOf('</table>'));

describe('MessageList', () => {
	it('a card shows state, channel, time and recipient, with the app and the error on its last line', () => {
		expect(textOf(cards(html([message()])))).toBe(
			'Today Failed Email 10:00 user5@example.com homelab · Timed out'
		);
	});

	it('the table has a column for each thing that is compared', () => {
		const text = textOf(table(html([message()])));
		expect(text).toContain('Time State Recipient App Attempts Error');
		expect(text).toContain(
			'10:00 Failed user5@example.com · Email homelab · Timed out homelab 2 Timed out'
		);
	});

	it('both group their rows by day, each under one heading', () => {
		const body = html([
			message({ id: 'a' }),
			message({ id: 'b', createdAt: '2026-11-13T00:01:00.000Z' }),
			message({ id: 'c', createdAt: '2026-11-12T23:59:00.000Z' }),
			message({ id: 'd', createdAt: '2025-11-12T23:59:00.000Z' })
		]);
		expect(elements(cards(body), 'h2')).toHaveLength(3);
		expect(textOf(cards(body))).toMatch(/^Today .* Yesterday Failed .* 12 Nov 2025 Failed /);
		const groups = table(body).split('<tbody').slice(1).map(textOf);
		expect(groups).toHaveLength(3);
		expect(groups[1]).toContain('Yesterday');
		expect(groups[1]).toContain('23:59');
		// One heading per layout, three columns wide below 1280 px and six from there.
		const heads = elements(table(body), 'th').filter((h) => h.scope === 'rowgroup');
		expect(heads.map((h) => h.colspan)).toEqual(['3', '6', '3', '6', '3', '6']);
	});

	it('says the zone once, below the list', () => {
		const text = textOf(html([message(), message({ id: 'b' })]));
		expect(text).toMatch(/Times are in UTC$/);
		expect(text.split('UTC')).toHaveLength(2);
	});

	it('marks an outcome with its colour beside the word, and keeps the space for the others', () => {
		const swatches = (state: string) => {
			const body = html([message({ state })]);
			const of = (part: string) =>
				elements(part, 'span').filter((s) => s.class?.includes('size-2.5'));
			return [of(cards(body)), of(table(body))].map((s) =>
				s.map((x) => /--outcome-\w+/.exec(x.class)?.[0] ?? 'none')
			);
		};
		expect(swatches('failed')).toEqual([['--outcome-failed'], ['--outcome-failed']]);
		expect(swatches('delivered')).toEqual([['--outcome-delivered'], ['--outcome-delivered']]);
		expect(swatches('queued')).toEqual([[], ['none']]);
	});

	it('does not repeat as an error what the state already says', () => {
		for (const state of ['bounced', 'complained', 'expired']) {
			const body = html([message({ state, errorType: state })]);
			expect(textOf(cards(body))).toMatch(/homelab$/);
		}
	});

	it('links each message, with the list it is in when that is not the plain one', () => {
		const hrefs = (list: string) => [
			...new Set(elements(html([message({ id: 'm 1' })], list), 'a').map((a) => a.href))
		];
		expect(hrefs('')).toEqual(['/messages/m%201']);
		expect(hrefs('range=30d&app=x&recipient=a%40b.test')).toEqual([
			'/messages/m%201?list=range%3D30d%26app%3Dx%26recipient%3Da%2540b.test'
		]);
	});

	it('hostile stored data is text: escaped, never markup', () => {
		const hostile = message({
			recipient: '<script>alert(1)</script>@x.io',
			app: '"><img src=x onerror=alert(1)>',
			errorType: '<b>boom</b>'
		});
		const body = html([hostile]);
		expect(body).not.toContain('<script>');
		expect(body).not.toContain('<img');
		expect(body).not.toContain('<b>');
		expect(textOf(body)).toContain('&lt;script>alert(1)&lt;/script>@x.io');
		expect(textOf(body)).toContain('· &lt;b>boom&lt;/b>');
	});
});
