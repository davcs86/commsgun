import { goto, preloadData } from '$app/navigation';
import type { PageData } from './$types';

// What the probe's sheet has beyond the kit's DrawerHost, which opens and closes it.

/**
 * The page's data loaded again inside the sheet. Another page is gone to, as the link to the sheet does; without a
 * connection there is no page to go to, so the sheet stays, with nothing new (null).
 */
export async function reloadChoices(attempt: number): Promise<PageData | null> {
	// A preload is kept by its address, so each attempt has its own.
	const result = await preloadData(`/probe?try=${attempt}`);
	if (result.type === 'loaded' && result.status === 200) return result.data as PageData;
	if (navigator.onLine) await goto('/probe');
	return null;
}
