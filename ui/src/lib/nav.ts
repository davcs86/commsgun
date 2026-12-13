import type { NavEntry } from '@hom3lab/tenant-kit-ui';

/** The app's own entries in the main navigation, after the kit's. */
export const nav: NavEntry[] = [
	{ href: '/', label: 'Overview', primary: true },
	{ href: '/messages', label: 'Messages', primary: true },
	{ href: '/probe', label: 'Send probe', note: 'A hello-world message as app ops' }
];
