import { parseFilters } from '../../lib/filters.js';
import { PermProbeSend } from '../../lib/permissions.js';
import { commsgun, facets, overview, section, stats } from '../../lib/server/commsgun.js';
import { toMessageFilter } from '../../lib/server/filter.js';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const filters = parseFilters(event.url.searchParams, new Date());
	const api = commsgun(event);
	const [user, statsSection, overviewSection, facetsSection] = await Promise.all([
		event.locals.user,
		section('GetStats', api.getStats({ filter: toMessageFilter(filters) }), stats),
		section('GetOverview', api.getOverview({}), overview),
		section('GetFacets', api.getFacets({}), facets)
	]);
	return {
		filters,
		stats: statsSection,
		overview: overviewSection,
		facets: facetsSection,
		canProbe: user?.permissions.includes(PermProbeSend) ?? false
	};
};
