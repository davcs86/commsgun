import { randomBytes, randomUUID } from 'node:crypto';
import { DatabaseSync } from 'node:sqlite';
import { expect, test, type Page } from '@playwright/test';

// scripts/ui-e2e.sh exports SERVICE_KEYS (a throwaway key per service class, named after it) and SMOKE_ENV's
// COMMSGUN_CONFIG, which the API it starts reads.
type AppConfig = {
	id: string;
	channels: Record<string, { per_minute: number; per_day: number; default_sender?: string }>;
};
const config = JSON.parse(process.env.COMMSGUN_CONFIG ?? '{"apps":[]}') as {
	apps: AppConfig[];
};
const serviceKeys = JSON.parse(process.env.SERVICE_KEYS ?? '{}') as Record<string, { key: string }>;
const ENQUEUE_URL = 'http://127.0.0.1:9200/v1/messages';

/** The probe's app, as the API's COMMSGUN_CONFIG has it, if it has one. */
export const ops = config.apps.find((a) => a.id === 'ops');
/** Why a probe test fails when the run's API has no app ops, which scripts/smoke-contract.sh gives it. */
export const opsMissing =
	'scripts/smoke-contract.sh: COMMSGUN_CONFIG has app ops and SMOKE_SERVICES keys it (SMOKE_SERVICES=(ops:app))';

/** The default sender of app `app`'s email, as COMMSGUN_CONFIG gives it. */
export const appSender =
	config.apps.find((a) => a.id === 'app')?.channels.email?.default_sender ?? '';

/** A label no other test's messages carry; a recipient filter on it shows only this test's messages. */
export const tag = () => `e2e${randomBytes(5).toString('hex')}`;

/**
 * Enqueues one email per recipient as app `app` on 9200, ten recipients per request, waiting out the per-minute limit
 * the run's other tests may have used. Returns the message ids in recipient order.
 */
export async function enqueue(recipients: string[]): Promise<string[]> {
	const key = serviceKeys.app?.key;
	expect(key, 'SERVICE_KEYS has a key for app').toBeTruthy();
	const ids: string[] = [];
	for (let i = 0; i < recipients.length; i += 10) {
		const to = recipients.slice(i, i + 10);
		const idempotency = randomUUID();
		for (let tries = 0; ; tries++) {
			const res = await fetch(ENQUEUE_URL, {
				method: 'POST',
				headers: {
					authorization: `Bearer ${key}`,
					'content-type': 'application/json',
					'idempotency-key': idempotency,
					'x-commsgun-app': 'app'
				},
				body: JSON.stringify({
					channel: 'email',
					to,
					subject: 'e2e',
					text: 'e2e'
				})
			});
			if (res.status === 429 && tries < 3) {
				const wait = (Math.min(Number(res.headers.get('retry-after') ?? '1'), 61) + 0.5) * 1000;
				test.info().setTimeout(test.info().timeout + wait);
				await new Promise((r) => setTimeout(r, wait));
				continue;
			}
			expect(res.status, 'enqueue answers 202').toBe(202);
			ids.push(...((await res.json()) as { message_ids: string[] }).message_ids);
			break;
		}
	}
	return ids;
}

/** n recipients under one tag. */
export const recipients = (t: string, n: number) =>
	Array.from({ length: n }, (_, i) => `${t}-${i}@example.test`);

type Recorded = {
	recipient: string;
	state: string;
	/** Unix milliseconds. */
	createdAt: number;
	finalAt?: number;
	errorType?: string;
	/** Without it, app `app`. */
	app?: string;
	/** One attempt per entry: its error type, or null for an accepted one. */
	attempts?: (string | null)[];
};

/**
 * Writes a message as the run's fake provider never leaves one (failed, bounced, days old) to the API's
 * database, and returns its id. The worker takes no message in a final state.
 */
export function record(m: Recorded): string {
	expect(process.env.DATA_DIR, 'scripts/ui-e2e.sh exports DATA_DIR').toBeTruthy();
	const id = randomUUID();
	const { app = 'app', attempts = [] } = m;
	const finalAt = m.finalAt ?? m.createdAt + 1000;
	const db = new DatabaseSync(`${process.env.DATA_DIR}/commsgun.db`);
	try {
		db.exec('PRAGMA busy_timeout=5000; BEGIN IMMEDIATE');
		db.prepare(
			'INSERT INTO requests (id, app, idempotency_key, body_hash, created_at) VALUES (?, ?, ?, ?, ?)'
		).run(id, app, id, new Uint8Array(32), m.createdAt);
		db.prepare(
			`INSERT INTO messages (id, request_id, app, channel, recipient, sender, state, attempts, error_type, provider,
				created_at, updated_at, final_at, expires_at) VALUES (?, ?, ?, 'email', ?, ?, ?, ?, ?, 'fake', ?, ?, ?, ?)`
		).run(
			id,
			id,
			app,
			m.recipient,
			appSender,
			m.state,
			attempts.length,
			m.errorType ?? null,
			m.createdAt,
			finalAt,
			finalAt,
			m.createdAt + 86_400_000
		);
		attempts.forEach((errorType, i) =>
			db
				.prepare(
					`INSERT INTO attempts (message_id, n, started_at, duration_ms, outcome, error_type, message)
						VALUES (?, ?, ?, 120, ?, ?, ?)`
				)
				.run(
					id,
					i + 1,
					m.createdAt + i,
					errorType ? 'retryable' : 'accepted',
					errorType,
					errorType ? `answer ${i + 1}` : ''
				)
		);
		db.exec('COMMIT');
	} finally {
		db.close();
	}
	return id;
}

/** The messages in the list: its cards on a phone, its table rows from 768 px up. */
export const rows = (page: Page) =>
	page.getByTestId('message').or(page.getByTestId('message-row')).filter({ visible: true });

/** A button at the top of the overview and of the list, and the sheet it opens. */
export const opener = (page: Page, name: 'Filters' | 'Custom range') =>
	page.getByRole('main').getByRole('button', { name });
export async function openSheet(page: Page, name: 'Filters' | 'Custom range') {
	const sheet = page.getByRole('dialog', { name });
	await opener(page, name).click();
	await expect(sheet).toBeVisible();
	return sheet;
}

/** A day of UTC as a page in timeZone writes it: with its year when that is not the current one there. */
export function dayName(ms: number, timeZone = 'UTC'): string {
	const [, day, month, year] = new Date(ms).toUTCString().split(' ');
	const label = `${Number(day)} ${month}`;
	const current = new Intl.DateTimeFormat('en-US', { timeZone, year: 'numeric' }).format();
	return year === current ? label : `${label} ${year}`;
}

/** How far the page scrolls sideways. */
export const sideways = (page: Page) =>
	page.evaluate(() => Math.max(0, document.scrollingElement!.scrollWidth - innerWidth));

/** The design system's floor, as the kit's targets.spec.ts measures it, on what is visible under root. */
export async function floor(page: Page, root = 'body') {
	return page.evaluate((selector) => {
		const scope = document.querySelector(selector) ?? document.body;
		const shown = (el: Element) => {
			const box = el.getBoundingClientRect();
			return el.checkVisibility({ visibilityProperty: true }) && box.width > 1 && box.height > 1;
		};
		const small: string[] = [];
		for (const el of scope.querySelectorAll('a, button, input, select, textarea, summary')) {
			if (!shown(el) || (el instanceof HTMLInputElement && el.type === 'hidden')) continue;
			const target = el.closest('label') ?? el;
			const { width, height } = target.getBoundingClientRect();
			if (width < 43.99 || height < 43.99) small.push(`${el.tagName} "${el.textContent?.trim()}"`);
		}
		const tiny: string[] = [];
		const walker = document.createTreeWalker(scope, NodeFilter.SHOW_TEXT);
		for (let n = walker.nextNode(); n; n = walker.nextNode()) {
			const el = n.parentElement;
			if (!n.textContent?.trim() || !el || !shown(el)) continue;
			if (parseFloat(getComputedStyle(el).fontSize) < 11.99) tiny.push(n.textContent.trim());
		}
		return { small, tiny };
	}, root);
}
