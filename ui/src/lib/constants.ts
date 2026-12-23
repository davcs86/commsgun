export const TEXT_FILTER_MAX_BYTES = 200;
export const MAX_CUSTOM_RANGE_MS = 30 * 24 * 60 * 60 * 1000;
// 30 calendar days that end daylight saving time last an hour more.
export const DAYLIGHT_SAVING_MS = 60 * 60 * 1000;
// The API's AdminMaxRange: it counts 30 days and some minutes as 31 whole days, and refuses a longer range.
export const API_MAX_RANGE_MS = 31 * 24 * 60 * 60 * 1000;

export const DAY_SECONDS = 86400;
export const RANGE_SECONDS = {
	'1h': 3600,
	'3h': 3 * 3600,
	'6h': 6 * 3600,
	'12h': 12 * 3600,
	'24h': 24 * 3600,
	'3d': 3 * 86400,
	'7d': 7 * 86400,
	'14d': 14 * 86400,
	'30d': 30 * 86400
} as const;
export const REFRESH_INTERVAL_MS = 30_000;
export const CONNECTION_TIMEOUT_MS = 10_000;
export const PROBE_DESTINATION_MAX = 320;
export const PROBE_KEY = /^[A-Za-z0-9-]{1,64}$/;
export const PROVIDER_NAME = /^[a-z0-9-]{1,32}$/;
