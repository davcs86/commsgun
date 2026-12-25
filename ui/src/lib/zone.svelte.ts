import { readerZone } from '@hom3lab/tenant-kit-ui';

/** The zone a component writes its times in: UTC, as the server does, until it is mounted, then the browser's. */
export function pageZone(): { readonly current: string } {
	const reader = readerZone();
	return {
		get current() {
			return reader.current ?? 'UTC';
		}
	};
}
