import { describe, expect, it } from 'vitest';
import {
	describeProvider,
	editHref,
	parseSettings,
	providerValues,
	refusedField,
	typeChoices,
	valuesOf
} from './providers.js';
import { provider, providerTypes } from './testing/fixtures.js';

const [resend, mailgun] = providerTypes;

const values = (fields: Record<string, string>) => {
	const form = new FormData();
	const all = { label: 'Mailgun', domain: 'mg.example.com', region: 'eu', per_minute: '60', per_day: '10', per_month: '' };
	for (const [name, value] of Object.entries({ ...all, ...fields })) form.set(name, value);
	return providerValues(form);
};

describe('parseSettings', () => {
	it('gives the settings, trimmed, with an empty limit as none', () => {
		const v = values({ label: ' Mailgun EU ', domain: ' MG.Example.com ', per_day: ' 10 ' });
		expect(parseSettings(v, mailgun)).toEqual({
			settings: { label: 'Mailgun EU', domain: 'mg.example.com', region: 'eu', perMinute: 60n, perDay: 10n, perMonth: 0n },
			errors: []
		});
	});

	it.each([
		['a day', { per_day: '10', per_month: '' }],
		['a month', { per_day: '', per_month: '500' }],
		['both', { per_day: '10', per_month: '500' }]
	])('takes a limit for %s', (_name, limits) => {
		expect(parseSettings(values(limits), mailgun).errors).toEqual([]);
	});

	it.each([
		['no name', { label: ' ' }, ['label']],
		['no domain', { domain: '' }, ['domain']],
		['no region', { region: '' }, ['region']],
		['no limit', { per_day: '' }, ['per_day']],
		['limits of 0', { per_day: '0', per_month: '0' }, ['per_day']],
		['no minute limit', { per_minute: '' }, ['per_minute']],
		['a limit that is no number', { per_day: '1e3' }, ['per_day']],
		['a negative limit', { per_month: '-5' }, ['per_month']],
		['several at once', { label: '', per_day: 'ten', per_minute: '1.5' }, ['label', 'per_day', 'per_minute']]
	])('refuses %s on its field', (_name, fields, refused) => {
		const { errors } = parseSettings(values(fields), mailgun);
		expect(errors.map((e) => e.field)).toEqual(refused);
		expect(errors.every((e) => e.message)).toBe(true);
	});

	it('asks a domain and a region only of a type that needs them', () => {
		expect(parseSettings(values({ domain: '', region: '' }), resend).errors).toEqual([]);
	});

	it('reads back what Edit starts from', () => {
		const p = provider({ perDay: 0 });
		expect(valuesOf(p)).toMatchObject({ label: 'Mailgun EU', per_day: '', per_month: '3000' });
		expect(parseSettings(valuesOf(p), mailgun).settings).toEqual({
			label: p.label, domain: p.domain, region: p.region, perMinute: 60n, perDay: 0n, perMonth: 3000n
		});
	});
});

describe('refusedField', () => {
	it.each([
		[{ name: 'label_taken', field: 'settings.label' }, 'label', /Another provider/],
		[{ name: 'limit_required', field: 'settings.per_day' }, 'per_day', /per month or both/],
		[{ name: 'invalid_request', field: 'settings.domain' }, 'domain', /mg\.example\.com/],
		[{ name: 'credential_required', field: 'credential' }, 'credential', /key/]
	])('puts %o on its field', (refusal, field, message) => {
		expect(refusedField(refusal)).toMatchObject({ field, message: expect.stringMatching(message) });
	});

	it('leaves any other refusal to the form', () => {
		expect(refusedField(undefined)).toBeUndefined();
		expect(refusedField({ name: 'internal' })).toBeUndefined();
		expect(refusedField({ name: 'toString', field: 'constructor' })).toBeUndefined();
	});
});

describe('what the pages say of a provider', () => {
	it('offers each type once for each channel it serves', () => {
		expect(typeChoices(providerTypes).map((c) => c.value)).toEqual([
			'email/resend',
			'email/mailgun',
			'email/fake',
			'sms/fake'
		]);
	});

	it('names its type unless its name does, where it sends from, and its limits', () => {
		expect(describeProvider(provider(), providerTypes)).toEqual([
			'Mailgun',
			'Email',
			'mg.example.com (EU)',
			'100 a day',
			'3000 a month',
			'60 a minute'
		]);
		const imported = provider({ type: 'resend', label: 'Resend', domain: '', region: '', perMonth: 0 });
		expect(describeProvider(imported, providerTypes)).toEqual(['Email', '100 a day', '60 a minute']);
		expect(describeProvider(provider({ type: 'gone' }), [])[0]).toBe('gone');
	});

	it('has an address of its own for Edit', () => {
		expect(editHref({ channel: 'email', id: 'a/b?c' })).toBe('/providers/email/a%2Fb%3Fc/edit');
	});
});
