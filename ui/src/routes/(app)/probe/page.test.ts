import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import { textOf } from '../../../lib/testing/html.js';
import Page from './+page.svelte';

// The view the e2e run cannot reach, since its API always has app ops (scripts/smoke-contract.sh SMOKE_SERVICES).
const page = (options: unknown) =>
	render(Page, { props: { data: { key: 'k', options }, form: null } as never }).body;

describe('the probe page', () => {
	it('without app ops explains and offers no Send', () => {
		const body = page({ ok: true, data: { app: 'ops', available: false, channels: [] } });
		expect(textOf(body)).toContain('App ops is not configured, so probes cannot be sent.');
		expect(body).not.toContain('action="/probe"');
	});

	it('with app ops offers the form', () => {
		const body = page({
			ok: true,
			data: {
				app: 'ops',
				available: true,
				channels: [
					{ channel: 'email', enabled: true, provider: 'fake', sender: 'probe@commsgun.test' }
				]
			}
		});
		expect(textOf(body)).not.toContain('is not configured');
		expect(body).toContain('action="/probe"');
	});
});
