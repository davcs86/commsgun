import { parseFilters } from '../../../lib/filters.js';
import { commsgun, facets, message, section } from '../../../lib/server/commsgun.js';
import { toMessageFilter } from '../../../lib/server/filter.js';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const filters = parseFilters(event.url.searchParams, new Date());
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
	return { filters, messages, facets: facetsSection };
};
