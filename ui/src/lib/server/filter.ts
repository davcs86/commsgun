import { timestampFromDate } from '@bufbuild/protobuf/wkt';
import type { Filters } from '../filters.js';

/** The request's MessageFilter: always absolute from and to, and only the filters that are set (UI-04). */
export function toMessageFilter(f: Filters) {
	return {
		from: timestampFromDate(f.from),
		to: timestampFromDate(f.to),
		channel: f.channel ?? '',
		app: f.app ?? '',
		state: f.state ?? '',
		errorType: f.errorType ?? '',
		recipient: f.recipient ?? '',
		sender: f.sender ?? ''
	};
}
