// tenantkit: generated, do not edit
import { defineConfig, type ReporterDescription } from '@playwright/test';

// The list reporter leaves out skip reasons; report-skips prints them.
const listReporter: ReporterDescription = ['list'];
const skipsReporter: ReporterDescription = ['./e2e/report-skips.ts'];

// scripts/ui-e2e.sh starts the API and the UI and sets these.
const baseURL = process.env.E2E_ORIGIN;
const executablePath = process.env.PW_CHROMIUM;

export default defineConfig({
	testDir: 'e2e',
	testIgnore: 'visual/**',
	workers: 1,
	retries: 0,
	reporter: [listReporter, skipsReporter],
	use: {
		baseURL,
		// scripts/ui-e2e.sh starts the UI reading the client address from this header, as the image does.
		extraHTTPHeaders: { 'x-forwarded-for': '198.51.100.10' },
		reducedMotion: 'reduce',
		// A failed test leaves a screenshot next to its error context in test-results/, which scripts/ui-e2e.sh copies
		// to E2E_ARTIFACTS for CI to keep.
		screenshot: 'only-on-failure',
		launchOptions: executablePath ? { executablePath } : {}
	},
	projects: [
		{
			name: 'api-up',
			testIgnore: ['visual/**', 'api-down.spec.ts', 'nojs.spec.ts']
		},
		// Every kit form posts and answers without JavaScript.
		{ name: 'no-js', testMatch: 'nojs.spec.ts', use: { javaScriptEnabled: false } },
		{ name: 'api-down', testMatch: 'api-down.spec.ts' }
	]
});
