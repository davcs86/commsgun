import type { FormError } from '@hom3lab/tenant-kit-ui';
import { channelLabel, type Provider, type ProviderType } from './types.js';

export const ADD_PROVIDER = 'Add provider';

/** The provider form's settings as typed. The key is not among them: it never goes back to the browser. */
export type ProviderValues = Record<
	'label' | 'domain' | 'region' | 'per_minute' | 'per_day' | 'per_month',
	string
>;
export type ProviderSettings = {
	label: string;
	domain: string;
	region: string;
	perMinute: bigint;
	perDay: bigint;
	perMonth: bigint;
};

// By control id, which is also the last part of the field the API names in a refusal.
const RULES: Record<string, string> = {
	label: 'Enter a name of 1 to 60 characters',
	credential: 'Enter the key as the provider shows it',
	domain: 'Enter the domain as the provider shows it, such as mg.example.com',
	region: 'Choose the region the provider shows for the domain',
	per_minute: 'Enter a whole number of 1 or more',
	per_day: 'Enter a whole number, or nothing for no limit',
	per_month: 'Enter a whole number, or nothing for no limit'
};
const NAMED: Record<string, FormError> = {
	label_taken: { field: 'label', message: 'Another provider has this name' },
	limit_required: { field: 'per_day', message: 'Set a limit per day, per month or both' }
};
const rule = (field: string): FormError => ({ field, message: RULES[field] });

const text = (form: FormData, name: string) => {
	const v = form.get(name);
	return typeof v === 'string' ? v.trim() : '';
};

export const providerValues = (form: FormData): ProviderValues => ({
	label: text(form, 'label'),
	domain: text(form, 'domain').toLowerCase(),
	region: text(form, 'region'),
	per_minute: text(form, 'per_minute'),
	per_day: text(form, 'per_day'),
	per_month: text(form, 'per_month')
});

/** What Edit starts from. */
export const valuesOf = (p: Provider): ProviderValues => ({
	label: p.label,
	domain: p.domain,
	region: p.region,
	per_minute: String(p.perMinute),
	per_day: p.perDay ? String(p.perDay) : '',
	per_month: p.perMonth ? String(p.perMonth) : ''
});

/** The settings a form's values give, or what to correct; the API checks the ranges and the name. */
export function parseSettings(
	v: ProviderValues,
	type: ProviderType
): { settings: ProviderSettings; errors: FormError[] } {
	const errors: FormError[] = [];
	const count = (field: 'per_minute' | 'per_day' | 'per_month') => {
		if (/^\d{1,12}$/.test(v[field])) return BigInt(v[field]);
		if (v[field] !== '' || field === 'per_minute') errors.push(rule(field));
		return 0n;
	};
	if (v.label === '') errors.push(rule('label'));
	if (type.needsDomain && v.domain === '') errors.push(rule('domain'));
	if (type.needsDomain && v.region === '') errors.push(rule('region'));
	const [perDay, perMonth, perMinute] = [count('per_day'), count('per_month'), count('per_minute')];
	if (!errors.some((e) => e.field?.startsWith('per_')) && !perDay && !perMonth)
		errors.push(NAMED.limit_required);
	const { label, domain, region } = v;
	return { settings: { label, domain, region, perMinute, perDay, perMonth }, errors };
}

export const missingKey = () => rule('credential');

/** The field that a refusal of the API is about, in words; undefined when it names none of the form's. */
export function refusedField(refusal?: { name: string; field?: string }): FormError | undefined {
	if (!refusal) return undefined;
	if (Object.hasOwn(NAMED, refusal.name)) return NAMED[refusal.name];
	const field = refusal.field?.split('.').at(-1) ?? '';
	return Object.hasOwn(RULES, field) ? rule(field) : undefined;
}

/** One choice of Add provider: a type on one channel. */
export type TypeChoice = { value: string; channel: string; type: ProviderType };
export const typeChoices = (types: ProviderType[]): TypeChoice[] =>
	types.flatMap((type) =>
		type.channels.map((channel) => ({ value: `${channel}/${type.name}`, channel, type }))
	);

/** What a row of the list says of a provider under its name. */
export function describeProvider(p: Provider, types: ProviderType[]): string[] {
	const type = types.find((t) => t.name === p.type)?.label ?? p.type;
	return [
		type === p.label ? '' : type,
		channelLabel(p.channel),
		p.domain && `${p.domain} (${p.region.toUpperCase()})`,
		p.perDay ? `${p.perDay} a day` : '',
		p.perMonth ? `${p.perMonth} a month` : '',
		`${p.perMinute} a minute`
	].filter(Boolean);
}

export const editHref = (p: { channel: string; id: string }) =>
	`/providers/${encodeURIComponent(p.channel)}/${encodeURIComponent(p.id)}/edit`;
