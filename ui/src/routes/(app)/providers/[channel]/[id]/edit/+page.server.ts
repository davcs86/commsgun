import { error, fail, redirect } from '@sveltejs/kit';
import { refusalOf, toHttpError } from '@hom3lab/tenant-kit-server';
import type { FormError } from '@hom3lab/tenant-kit-ui';
import {
	parseSettings,
	providerValues,
	refusedField,
	valuesOf
} from '../../../../../../lib/providers.js';
import { commsgun, providers } from '../../../../../../lib/server/commsgun.js';
import type { Actions, PageServerLoad, RequestEvent } from './$types';

/** The provider the address names, and its type; 404 without one. */
async function named(event: RequestEvent | Parameters<PageServerLoad>[0]) {
	let list;
	try {
		list = providers(await commsgun(event).listProviders({}));
	} catch (err) {
		throw toHttpError(err);
	}
	const { channel, id } = event.params;
	const provider = list.providers.find((p) => p.channel === channel && p.id === id);
	const type = list.types.find((t) => t.name === provider?.type);
	if (!provider || !type) error(404, 'Not found');
	return { provider, type };
}

export const load: PageServerLoad = async (event) => {
	const { provider, type } = await named(event);
	const { channel, id, label, enabled, usable } = provider;
	return { provider: { channel, id, label, enabled, usable }, type, values: valuesOf(provider) };
};

export const actions: Actions = {
	default: async (event) => {
		const form = await event.request.formData();
		const { provider, type } = await named(event);
		const values = providerValues(form);
		const enabled = form.has('enabled');
		const refuse = (status: number, errors: FormError[], message?: string) =>
			fail(status, { values, enabled, errors, message });
		const { settings, errors } = parseSettings(values, type);
		if (errors.length > 0) return refuse(400, errors);
		const { channel, id } = provider;
		const credential = String(form.get('credential') ?? '').trim();
		try {
			await commsgun(event).updateProvider({ channel, id, settings, credential, enabled });
		} catch (err) {
			const failed = toHttpError(err);
			if (failed.status === 404) throw failed;
			const field = refusedField(refusalOf(err));
			return field ? refuse(400, [field]) : refuse(failed.status, [], failed.body.message);
		}
		redirect(
			303,
			event.request.headers.has('x-sveltekit-action') ? '/providers' : '/providers?saved=changed'
		);
	}
};
