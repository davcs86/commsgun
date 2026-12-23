import { error } from '@sveltejs/kit';
import { attempt, commsgun, message, section } from '../../../../lib/server/commsgun.js';
import type { PageServerLoad } from './$types';

const ID_MAX = 200;

export const load: PageServerLoad = async (event) => {
	const { id } = event.params;
	if (id.length > ID_MAX) error(404, 'Not found');
	const detail = await section('GetMessage', commsgun(event).getMessage({ id }), (r) => ({
		message: r.message ? message(r.message) : null,
		attempts: r.attempts.map(attempt)
	}));
	if ((!detail.ok && detail.reason === 'not_found') || (detail.ok && !detail.data.message)) {
		error(404, 'Not found');
	}
	return { now: new Date(), detail };
};
