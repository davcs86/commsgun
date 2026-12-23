import { parseFilters } from '../../../lib/filters.js';
import { commsgun, facets, message, section } from '../../../lib/server/commsgun.js';
import { toMessageFilter } from '../../../lib/server/filter.js';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const now = new Date();
	const filters = parseFilters(event.url.searchParams, now);
	const cursor = event.url.searchParams.get('cursor') ?? '';
	const api = commsgun(event);
	const [messages, facetsSection] = await Promise.all([
		section(
			'ListMessages',
			api.listMessages({ filter: toMessageFilter(filters), cursor }),
			(r) => ({
				items: r.items.map(message),
				nextCursor: r.nextCursor
			})
		),
		section('GetFacets', api.getFacets({}), facets)
	]);
	return { now, filters, messages, facets: facetsSection };
};
