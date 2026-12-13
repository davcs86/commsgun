import { page } from '$app/state';

/** The probe form's title: the sheet's and the page's. */
export const PROBE_TITLE = 'Send a hello-world probe';

/** The overview's open probe sheet: the probe page's loaded data, kept in page.state under its own key. */
export type ProbeSheet = { data: Record<string, unknown> };

export const openProbe = (): ProbeSheet | undefined =>
	(page.state as { probe?: ProbeSheet } | undefined)?.probe;
