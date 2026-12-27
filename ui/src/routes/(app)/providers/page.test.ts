import { render } from 'svelte/server';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { fakeApi, fakeEvent, refuse, type Handler } from '../../../lib/testing/api.js';
import { provider, providerTypes } from '../../../lib/testing/fixtures.js';
import { elements, textOf, withoutComments } from '../../../lib/testing/html.js';

const at = vi.hoisted(() => ({
	page: { url: new URL('http://ui.test/providers'), state: {}, form: null, status: 200 },
	api: undefined as unknown
}));
vi.mock('$app/state', () => ({ page: at.page }));
vi.mock('../../../lib/server/api.js', () => ({ server: () => ({ api: at.api }) }));

const list = await import('./+page.server.js');
const add = await import('./new/+page.server.js');
const edit = await import('./[channel]/[id]/edit/+page.server.js');
const { default: ListPage } = await import('./+page.svelte');
const { default: AddPage } = await import('./new/+page.svelte');
const { default: EditPage } = await import('./[channel]/[id]/edit/+page.svelte');

const KEY = 'mg-key-unique-0001';
const wire = { ...provider(), perMinute: '60', perDay: '100', perMonth: '3000' };
const listed: Handler = () => ({ providers: [wire], types: providerTypes, defaultPerMinute: '60' });
const ID = { channel: 'email', id: provider().id };
const FORM = {
	type: 'email/mailgun',
	label: 'Mailgun EU',
	credential: KEY,
	domain: 'mg.example.com',
	region: 'eu',
	per_minute: '60',
	per_day: '10',
	per_month: '500'
};

/** The option each drop-down shows. */
const chosen = (body: string) =>
	elements(body, 'option')
		.filter((o) => 'selected' in o)
		.map((o) => o.value);

let errors: ReturnType<typeof vi.spyOn>;
beforeEach(() => {
	errors = vi.spyOn(console, 'error').mockImplementation(() => {});
});
afterEach(() => errors.mockRestore());

function over(handlers: Record<string, Handler> = {}) {
	const fake = fakeApi({ ListProviders: listed, ...handlers });
	at.api = fake.api;
	return (rpc: string) => fake.calls.filter((c) => c.rpc === rpc).map((c) => c.body);
}

/** What the action answers: its data, a refusal's status and data, or where a redirect goes. */
async function posted(
	module: { actions: Record<string, unknown> },
	path: string,
	form: Record<string, string>,
	{ action = 'default', params = {} }: { action?: string; params?: Record<string, string> } = {}
) {
	const run = module.actions[action] as (event: unknown) => Promise<Record<string, unknown>>;
	return run(fakeEvent(path, { form, params })).catch((thrown: unknown) => thrown) as Promise<
		Record<string, unknown> & { status?: number; data?: Record<string, unknown> }
	>;
}

const html = (component: unknown, props: unknown) =>
	withoutComments(render(component as never, { props } as never).body);
const listPage = (over: Record<string, unknown> = {}, form: unknown = null) =>
	html(ListPage, {
		data: {
			providers: { ok: true, data: { providers: [provider()], types: providerTypes, defaultPerMinute: 60 } },
			permissions: ['provider:read', 'provider:manage'],
			...over
		},
		form
	});
const listing = (...providers: ReturnType<typeof provider>[]) => ({
	providers: { ok: true, data: { providers, types: providerTypes, defaultPerMinute: 60 } }
});

describe('the list', () => {
	it('loads the providers, and is told when it cannot', async () => {
		over();
		expect(await list.load(fakeEvent('/providers?saved=added') as never)).toEqual({
			...listing(provider()),
			saved: 'Provider added'
		});
		over({ ListProviders: () => refuse('unavailable') });
		expect(await list.load(fakeEvent('/providers?saved=%3Cb%3E') as never)).toEqual({
			providers: { ok: false, reason: 'unavailable' },
			saved: undefined
		});
	});

	it('shows each with its limits and offers Edit and Delete', () => {
		const body = listPage();
		expect(textOf(body)).toContain(
			'Mailgun EU Mailgun Email mg.example.com (EU) 100 a day 3000 a month 60 a minute'
		);
		expect(elements(body, 'a')).toContainEqual(
			expect.objectContaining({
				href: `/providers/email/${ID.id}/edit`,
				'data-drawer': 'Edit Mailgun EU'
			})
		);
		expect(elements(body, 'button')).toContainEqual(
			expect.objectContaining({ 'aria-label': 'Delete Mailgun EU' })
		);
	});

	it('marks one that is disabled, and one whose key cannot be read', () => {
		expect(textOf(listPage())).not.toMatch(/Disabled|Key needed/);
		expect(textOf(listPage(listing(provider({ enabled: false }))))).toContain('Disabled');
		expect(textOf(listPage(listing(provider({ usable: false }))))).toContain('Key needed');
	});

	it('without one says what that means and offers to add one', () => {
		const body = listPage(listing());
		expect(textOf(body)).toContain(
			'No providers yet Messages are held until a provider can send them. Add provider'
		);
		expect(textOf(body).split('Add provider')).toHaveLength(2);
	});

	it('offers a person who may only read it nothing to change', () => {
		const body = listPage({ permissions: ['provider:read'] });
		expect(textOf(body)).toContain('Mailgun EU');
		expect(textOf(body)).not.toMatch(/Add provider|Edit|Delete/);
	});

	it('that failed to load says so with Try again', () => {
		const down = { ok: false, reason: 'unavailable' };
		expect(textOf(listPage({ providers: down }))).toContain('Couldn’t load the providers.');
	});
});

describe('Delete', () => {
	const remove = (form: Record<string, string>) =>
		posted(list, '/providers?/delete', { ...ID, ...form }, { action: 'delete' });

	it('without JavaScript asks first, and says what follows', async () => {
		const deletes = over();
		const answer = await remove({});
		expect(answer).toEqual({ ...ID, asks: true });
		expect(deletes('DeleteProvider')).toEqual([]);
		const only = textOf(listPage({}, answer));
		expect(only).toContain('Delete Mailgun EU? Its key is erased');
		expect(only).toContain('No other email provider is enabled, so messages are held until one is.');
		const second = provider({ id: 'resend', type: 'resend', label: 'Resend' });
		expect(textOf(listPage(listing(provider(), second), answer))).not.toContain('No other');
		const off = listing(provider(), { ...second, enabled: false });
		expect(textOf(listPage(off, answer))).toContain('No other email provider is enabled');
	});

	it('confirmed deletes it, also when somebody else has', async () => {
		const deletes = over();
		expect(await remove({ confirmed: 'yes' })).toEqual({ ...ID, deleted: true });
		expect(deletes('DeleteProvider')).toEqual([ID]);
		over({ DeleteProvider: () => refuse('not_found') });
		expect(await remove({ confirmed: 'yes' })).toEqual({ ...ID, deleted: true });
	});

	it('that failed keeps the question, with the reason', async () => {
		over({ DeleteProvider: () => refuse('unavailable') });
		const answer = await remove({ confirmed: 'yes' });
		expect(answer).toMatchObject({ status: 503, data: { asks: true } });
		expect(textOf(listPage({}, answer.data))).toContain('Couldn’t delete.');
	});
});

describe('Add provider', () => {
	const create = (form: Record<string, string>) => posted(add, '/providers/new', form);

	it('creates it and goes back to the list', async () => {
		const creates = over();
		expect(await create(FORM)).toMatchObject({ status: 303, location: '/providers?saved=added' });
		expect(creates('CreateProvider')).toEqual([
			{
				channel: 'email',
				type: 'mailgun',
				credential: KEY,
				settings: {
					label: 'Mailgun EU',
					domain: 'mg.example.com',
					region: 'eu',
					perMinute: '60',
					perDay: '10',
					perMonth: '500'
				}
			}
		]);
	});

	it('refuses what is missing on its field, before the API is asked, and never returns the key', async () => {
		const creates = over();
		const refused = await create({ ...FORM, label: '', per_day: 'ten' });
		expect(refused).toMatchObject({ status: 400, data: { choice: 'email/mailgun' } });
		const problems = refused.data?.errors as { field: string }[];
		expect(problems.map((e) => e.field)).toEqual(['label', 'per_day']);
		expect(JSON.stringify(refused)).not.toContain(KEY);
		const keyless = await create({ ...FORM, credential: ' ' });
		expect(keyless.data?.errors).toEqual([expect.objectContaining({ field: 'credential' })]);
		expect(await create({ ...FORM, type: 'sms/resend' })).toMatchObject({
			status: 400,
			data: { message: 'Choose a provider.' }
		});
		expect(creates('CreateProvider')).toEqual([]);
	});

	it('puts a refusal of the API on its field, and tells any other failure at the form', async () => {
		over({ CreateProvider: () => refuse('already_exists', 'label_taken') });
		expect((await create(FORM)).data?.errors).toEqual([
			{ field: 'label', message: 'Another provider has this name' }
		]);
		over({ CreateProvider: () => refuse('unavailable', `boom ${KEY}`) });
		const failed = await create(FORM);
		expect(failed).toMatchObject({ status: 503, data: { errors: [] } });
		expect(JSON.stringify(failed)).not.toContain(KEY);
		expect(errors.mock.calls.join()).not.toContain(KEY);
	});

	it('without JavaScript shows the fields of every type, and says which are whose', () => {
		const body = html(AddPage, { data: { types: providerTypes, defaultPerMinute: 60 }, form: null });
		const inputs = elements(body, 'input');
		const options = elements(body, 'option');
		expect(options.map((o) => o.value)).toEqual(
			['email/resend', 'email/mailgun', 'email/fake', 'sms/fake', 'us', 'eu']
		);
		expect(chosen(body)).toEqual(['email/resend', 'us']);
		expect(textOf(body)).toContain('Mailgun · Email');
		expect(inputs).toContainEqual(expect.objectContaining({ name: 'per_minute', value: '60' }));
		expect(inputs).toContainEqual(expect.objectContaining({ name: 'credential', type: 'password' }));
		expect(textOf(body)).toContain('Only for Mailgun');
	});

	it('after a refusal keeps the choice and every value but the key', async () => {
		over();
		const { data: form } = await create({ ...FORM, label: '' });
		const body = html(AddPage, { data: { types: providerTypes, defaultPerMinute: 60 }, form });
		const inputs = elements(body, 'input');
		expect(chosen(body)).toEqual(['email/mailgun', 'eu']);
		expect(inputs.find((i) => i.name === 'domain')?.value).toBe('mg.example.com');
		expect(inputs.find((i) => i.name === 'credential')?.value ?? '').toBe('');
		expect(textOf(body)).toContain('Check the fields with a message. Enter a name');
	});
});

describe('Edit provider', () => {
	const save = (form: Record<string, string>, id = ID.id) =>
		posted(edit, editPath, form, { params: { ...ID, id } });
	const editPath = `/providers/email/${ID.id}/edit`;
	const load = (id = ID.id) =>
		(edit.load(fakeEvent(editPath, { params: { ...ID, id } }) as never) as Promise<unknown>).catch(
			(thrown: unknown) => thrown
		);

	it('starts from what is stored, without the key', async () => {
		over();
		const data = await load();
		const body = html(EditPage, { data, form: null });
		const inputs = elements(body, 'input');
		expect(inputs.find((i) => i.name === 'per_month')?.value).toBe('3000');
		expect(inputs.find((i) => i.name === 'enabled')).toHaveProperty('checked');
		expect(textOf(body)).toContain('Leave it empty to keep the key in use');
	});

	it('shows the stored region, and after a refusal the one that was picked', async () => {
		for (const [region, other] of [
			['us', 'eu'],
			['eu', 'us']
		]) {
			over({ ListProviders: () => ({ ...listed({}), providers: [{ ...wire, region }] }) });
			const data = await load();
			expect(chosen(html(EditPage, { data, form: null }))).toEqual([region]);
			const { data: form } = await save({ ...FORM, label: '', region: other });
			expect(chosen(html(EditPage, { data, form }))).toEqual([other]);
		}
	});

	it('says that a key which cannot be read is needed again', async () => {
		over({ ListProviders: () => ({ ...listed({}), providers: [{ ...wire, usable: false }] }) });
		expect(textOf(html(EditPage, { data: await load(), form: null }))).toContain(
			'The stored key can’t be read any more. Enter it again.'
		);
	});

	it('saves the settings, an empty key as none, and a box without a tick as disabled', async () => {
		const updates = over();
		const { type: _type, ...fields } = FORM;
		expect(await save({ ...fields, credential: '', enabled: 'on' })).toMatchObject({
			status: 303,
			location: '/providers?saved=changed'
		});
		await save({ ...fields, per_month: '' });
		const [kept, changed] = updates('UpdateProvider');
		expect(kept).toMatchObject({ ...ID, enabled: true, settings: { perDay: '10', perMonth: '500' } });
		expect(kept).not.toHaveProperty('credential');
		expect(changed).toMatchObject({ ...ID, credential: KEY });
		expect(changed).not.toHaveProperty('enabled');
	});

	it('of one that is gone is Not found, before the form and after it', async () => {
		over();
		expect(await load('mailgun-gone')).toMatchObject({ status: 404 });
		expect(await save(FORM, 'mailgun-gone')).toMatchObject({ status: 404 });
		over({ UpdateProvider: () => refuse('not_found') });
		expect(await save(FORM)).toMatchObject({ status: 404 });
	});
});
