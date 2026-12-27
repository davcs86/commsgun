import { fail, redirect } from '@sveltejs/kit';
import { refusalOf, toHttpError } from '@hom3lab/tenant-kit-server';
import type { FormError } from '@hom3lab/tenant-kit-ui';
import {
	missingKey,
	parseSettings,
	providerValues,
	refusedField,
	typeChoices
} from '../../../../lib/providers.js';
import { commsgun, providers } from '../../../../lib/server/commsgun.js';
import type { Actions, PageServerLoad, RequestEvent } from './$types';

async function known(event: RequestEvent | Parameters<PageServerLoad>[0]) {
	try {
		return providers(await commsgun(event).listProviders({}));
	} catch (err) {
		throw toHttpError(err);
	}
}

export const load: PageServerLoad = async (event) => {
	const { types, defaultPerMinute } = await known(event);
	return { types, defaultPerMinute };
};

export const actions: Actions = {
	default: async (event) => {
		const form = await event.request.formData();
		const choice = String(form.get('type') ?? '');
		const values = providerValues(form);
		const refuse = (status: number, errors: FormError[], message?: string) =>
			fail(status, { choice, values, errors, message });
		const chosen = typeChoices((await known(event)).types).find((c) => c.value === choice);
		if (!chosen) return refuse(400, [], 'Choose a provider.');
		const { channel, type } = chosen;
		const { settings, errors } = parseSettings(values, type);
		const credential = String(form.get('credential') ?? '').trim();
		if (type.needsCredential && credential === '') errors.push(missingKey());
		if (errors.length > 0) return refuse(400, errors);
		try {
			await commsgun(event).createProvider({ channel, type: type.name, settings, credential });
		} catch (err) {
			const { status, body } = toHttpError(err);
			const field = refusedField(refusalOf(err));
			return field ? refuse(400, [field]) : refuse(status, [], body.message);
		}
		// With JavaScript (SvelteKit's header) savedAs says it; without it the list does.
		redirect(
			303,
			event.request.headers.has('x-sveltekit-action') ? '/providers' : '/providers?saved=added'
		);
	}
};
