import { fail } from '@sveltejs/kit';
import { toHttpError } from '@hom3lab/tenant-kit-server';
import { commsgun, providers, section } from '../../../lib/server/commsgun.js';
import type { Actions, PageServerLoad } from './$types';

// What a page of its own saved without JavaScript, by the word its redirect carries: never text from the address.
const SAVED = new Map([
	['added', 'Provider added'],
	['changed', 'Provider changed']
]);

export const load: PageServerLoad = async (event) => ({
	providers: await section('ListProviders', commsgun(event).listProviders({}), providers),
	saved: SAVED.get(event.url.searchParams.get('saved') ?? '')
});

const text = (form: FormData, name: string) => {
	const v = form.get(name);
	return typeof v === 'string' ? v : '';
};

export const actions: Actions = {
	// Without JavaScript a post without `confirmed` comes back asking; with it a dialog has asked.
	delete: async (event) => {
		const form = await event.request.formData();
		const about = { channel: text(form, 'channel'), id: text(form, 'id') };
		if (text(form, 'confirmed') !== 'yes') return { ...about, asks: true };
		try {
			await commsgun(event).deleteProvider(about);
		} catch (err) {
			const { status, body } = toHttpError(err);
			// Somebody else deleted it: what was asked for is so.
			if (status !== 404) return fail(status, { ...about, asks: true, message: body.message });
		}
		return { ...about, deleted: true };
	}
};
