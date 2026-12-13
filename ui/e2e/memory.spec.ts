import { execFileSync } from 'node:child_process';
import { readdirSync, readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { expect, test } from '@playwright/test';
import { enqueue, recipients, tag } from './commsgun';
import { origin, person, signIn } from './env';

// The dashboard's memory at the edge's limit: the built UI runs as scripts/ui-smoke.sh runs its image (the
// Dockerfile's base, read-only, no capabilities, --memory services.ui.mem_limit), on the API this run started, and a
// scripted session's peak resident set (VmHWM) stays under 75 % of that limit. Node sizes its heap from the
// container's limit, so the peak is measured there, not in the run's own UI. E2E_UI_BASE_IMAGE names another copy of
// the base image (a registry mirror of the same digest).
const SHARE = 0.75;
const ROUNDS = 10;
const PORT = 13009;
const NAME = `commsgun-ui-memory-${process.pid}`;
// The run's UI holds these; the container's UI needs the same to reach the API and the provider.
const SHARED = [
	'API_BASE_URL',
	'INTERNAL_API_TOKEN',
	'OIDC_ISSUER',
	'OIDC_CLIENT_ID',
	'OIDC_CLIENT_SECRET',
	'SESSION_SEAL_KEY'
];

const docker = (...args: string[]) =>
	execFileSync('docker', args, { encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'] }).trim();

/** services.ui.mem_limit of platform-tenant.yml, as the smokes read it. */
const memLimit = () =>
	execFileSync('go', ['tool', 'tenantkit', 'manifest', 'mem-limit', 'ui'], {
		cwd: '..',
		encoding: 'utf8'
	}).trim();

function bytes(size: string): number {
	const m = size.match(/^(\d+)([kmg]?)b?$/i);
	if (!m) throw new Error(`${size} is not a size`);
	return Number(m[1]) * { '': 1, k: 1024, m: 1024 ** 2, g: 1024 ** 3 }[m[2].toLowerCase() as 'k'];
}

/** The environment of the UI scripts/ui-e2e.sh started (`node ui/build` on the origin's port). */
function runUiEnv(): Record<string, string> {
	const port = new URL(origin).port;
	for (const pid of readdirSync('/proc').filter((d) => /^\d+$/.test(d))) {
		try {
			if (
				!readFileSync(`/proc/${pid}/cmdline`, 'utf8')
					.split('\0')
					.some((a) => a.endsWith('ui/build'))
			)
				continue;
			const env = Object.fromEntries(
				readFileSync(`/proc/${pid}/environ`, 'utf8')
					.split('\0')
					.filter(Boolean)
					.map((kv) => [kv.slice(0, kv.indexOf('=')), kv.slice(kv.indexOf('=') + 1)])
			);
			if (env.PORT === port) return env;
		} catch {
			// Gone, or not ours to read.
		}
	}
	throw new Error(`no node ui/build process with PORT=${port}`);
}

test('a dashboard session at the edge mem_limit peaks under 75 % of it', async ({ browser }) => {
	test.setTimeout(300_000);
	const baseImage =
		process.env.E2E_UI_BASE_IMAGE ||
		readFileSync('Dockerfile', 'utf8').match(/^FROM (\S+)/m)?.[1] ||
		'';
	const limit = memLimit();
	const run = runUiEnv();
	const [id] = await enqueue(recipients(tag(), 2));

	docker('rm', '-f', NAME);
	// Each shared value reaches docker by environment, never on its command line.
	execFileSync(
		'docker',
		[
			'run',
			'-d',
			'--name',
			NAME,
			'--network',
			'host',
			'--read-only',
			'--cap-drop',
			'ALL',
			'--security-opt',
			'no-new-privileges',
			'--memory',
			limit,
			'--user',
			'10001:10001',
			'-w',
			'/app',
			'-v',
			`${resolve('build')}:/app/build:ro`,
			'-v',
			`${resolve('package.json')}:/app/package.json:ro`,
			...SHARED.flatMap((name) => ['-e', name]),
			'-e',
			'NODE_ENV=production',
			'-e',
			'HOST=127.0.0.1',
			'-e',
			`PORT=${PORT}`,
			'-e',
			`ORIGIN=http://localhost:${PORT}`,
			'-e',
			'ADDRESS_HEADER=x-forwarded-for',
			'-e',
			'XFF_DEPTH=1',
			baseImage,
			'node',
			'build'
		],
		{
			env: { ...process.env, ...Object.fromEntries(SHARED.map((n) => [n, run[n] ?? ''])) },
			stdio: 'ignore'
		}
	);
	const context = await browser.newContext({ baseURL: `http://localhost:${PORT}` });
	try {
		await expect(async () => {
			expect((await context.request.get('/healthz')).status()).toBe(200);
		}).toPass({ timeout: 30_000 });
		const page = await context.newPage();
		await signIn(page, person);
		for (let round = 0; round < ROUNDS; round++) {
			for (const range of ['1h', '24h', '7d', '30d']) {
				await page.goto(`/?range=${range}`);
				await expect(page.getByTestId('stat-tiles')).toBeVisible();
			}
			await page.goto('/?range=7d&channel=email&state=sent&app=app');
			await page.goto('/messages?range=30d');
			const older = page.getByRole('link', { name: 'Older' });
			if (await older.count()) await older.click();
			await page.goto(`/messages/${id}`);
			await expect(page.getByTestId('metadata')).toBeVisible();
			await page.goto('/probe');
			await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
		}
		const status = docker('exec', NAME, 'cat', '/proc/1/status');
		const peak = Number(status.match(/^VmHWM:\s+(\d+) kB$/m)?.[1]) * 1024;
		expect(docker('inspect', '--format', '{{.State.OOMKilled}}', NAME)).toBe('false');
		console.log(`UI peak ${(peak / 1024 ** 2).toFixed(1)} MiB at mem_limit ${limit}`);
		expect(peak, `peak RSS under ${SHARE * 100} % of ${limit}`).toBeLessThan(SHARE * bytes(limit));
	} finally {
		await context.close();
		docker('rm', '-f', NAME);
	}
});
