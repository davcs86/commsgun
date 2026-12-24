import GaugeIcon from '@lucide/svelte/icons/gauge';
import MailIcon from '@lucide/svelte/icons/mail';
import type { NavEntry } from '@hom3lab/tenant-kit-ui';

/** The app's own entries in the main navigation, before the kit's. */
export const nav: NavEntry[] = [
	{ href: '/', label: 'Overview', icon: GaugeIcon, primary: true },
	{ href: '/messages', label: 'Messages', icon: MailIcon, primary: true }
];
