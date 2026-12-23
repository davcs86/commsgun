import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import { elements, textOf } from '../testing/html.js';
import Breakdown from './Breakdown.svelte';

const rows = [
	{ key: 'trackstand', count: 40 },
	{ key: 'homelab', count: 9 }
];
const html = (over: Record<string, unknown> = {}) =>
	render(Breakdown, { props: { title: 'Messages by app', description: 'What it counts', rows, ...over } })
		.body;

describe('Breakdown', () => {
	it('says what it counts, and lists each name with its number', () => {
		const body = html();
		expect(textOf(body)).toBe('Messages by app What it counts trackstand 40 homelab 9');
		expect(elements(body, 'a')).toEqual([]);
	});

	it('names its keys in words when it is given them', () => {
		expect(textOf(html({ label: (k: string) => k.toUpperCase() }))).toContain('TRACKSTAND 40');
	});

	it('links each row to its messages when it is given where they are', () => {
		const body = html({ href: (key: string) => `/messages?app=${key}` });
		expect(elements(body, 'a').map((a) => a.href)).toEqual([
			'/messages?app=trackstand',
			'/messages?app=homelab'
		]);
		expect(textOf(body)).toBe('Messages by app What it counts trackstand 40 homelab 9');
	});

	it('says when there is nothing to count', () => {
		expect(textOf(html({ rows: [] }))).toContain('None in this range');
	});
});
