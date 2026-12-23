import { goto, preloadData } from '$app/navigation';
import { page } from '$app/state';

/** The probe form's title: the sheet's and the page's. */
export const PROBE_TITLE = 'Send probe';

/** The overview's open probe sheet: the probe page's loaded data, kept in page.state under its own key. */
export type ProbeSheet = { data: Record<string, unknown> };

export const openProbe = (): ProbeSheet | undefined =>
	(page.state as { probe?: ProbeSheet } | undefined)?.probe;

/** The probe page's data for one opening of the sheet; null when its address answers with another page. */
export async function probeData(href: string): Promise<ProbeSheet['data'] | null> {
	const result = await preloadData(href);
	if (result.type !== 'loaded' || result.status !== 200) return null;
	// A preload is kept, and with it the key of the opening before.
	return { ...result.data, key: crypto.randomUUID() };
}

/**
 * The data loaded again inside the sheet. Another page is gone to, as the link to the sheet does; without a connection
 * there is no page to go to, so the sheet stays, with nothing new (null).
 */
export async function reloadProbe(attempt: number): Promise<ProbeSheet['data'] | null> {
	// A preload is kept by its address, so each attempt has its own.
	const data = await probeData(`/probe?try=${attempt}`);
	if (!data && navigator.onLine) await goto('/probe');
	return data;
}
