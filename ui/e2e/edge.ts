import http from 'node:http';
import type { AddressInfo } from 'node:net';
import { test as base } from '@playwright/test';
import { origin } from './env';

// A real fault between the browser and the UI: a forward proxy that passes every request on until a test names some,
// by method and start of the path ("HEAD /account"), to hold, to lose or to refuse. It makes up no answer of the app's.
// It reaches the UI under test and no other address.

type Fault = { asked: number; answered: number[]; held?: Promise<void>; lose?: true; status?: number };

export type Edge = {
	/** Keeps each such request from the UI until release. */
	hold(request: string): Fault & { release: () => void };
	/** Lets each such request arrive, and drops the connection once the UI has answered. */
	lose(request: string): Fault;
	/** Answers each such request itself, as an edge that cannot reach the UI does. */
	refuse(request: string, status: 502 | 503): Fault;
	/** Passes everything on again. */
	mend(): void;
};

/** A test whose browser reaches the UI through its own edge. */
export const test = base.extend<{ edge: Edge & { server: string } }>({
	edge: async ({}, use) => {
		const faults = new Map<string, Fault>();
		const set = <F extends Partial<Fault>>(request: string, how: F) => {
			const fault = { asked: 0, answered: [], ...how };
			faults.set(request, fault);
			return fault;
		};
		const ui = new URL(origin);
		const server = http.createServer(async (req, res) => {
			const url = new URL(req.url ?? '', ui);
			if (url.origin !== ui.origin) return void res.writeHead(502).end();
			const asked = `${req.method} ${url.pathname}`;
			const fault = [...faults].find(([request]) => asked.startsWith(request))?.[1];
			if (fault) fault.asked++;
			await fault?.held;
			if (fault?.status) {
				req.resume();
				res.writeHead(fault.status, { 'content-type': 'text/html' }).end('<h1>Unreachable</h1>');
				return;
			}
			// One connection per request, on both sides: the browser sends a request again when a used one breaks.
			const headers = { ...req.headers, connection: 'close' };
			const to = { hostname: ui.hostname, port: ui.port, path: url.pathname + url.search };
			const passed = http.request({ ...to, method: req.method, headers, agent: false }, (answer) => {
				fault?.answered.push(answer.statusCode ?? 0);
				if (fault?.lose) return void answer.resume().on('end', () => req.socket.destroy());
				res.writeHead(answer.statusCode ?? 502, answer.headers);
				answer.pipe(res);
			});
			passed.on('error', () => req.socket.destroy());
			req.pipe(passed);
		});
		await new Promise<void>((up) => server.listen(0, '127.0.0.1', up));
		await use({
			server: `http://127.0.0.1:${(server.address() as AddressInfo).port}`,
			hold(request) {
				let release = () => {};
				const held = new Promise<void>((done) => (release = done));
				return Object.assign(set(request, { held }), { release });
			},
			lose: (request) => set(request, { lose: true }),
			refuse: (request, status) => set(request, { status }),
			mend: () => faults.clear()
		});
		server.closeAllConnections();
		server.close();
	},
	// Chromium goes to localhost past a proxy unless the list takes that back.
	proxy: async ({ edge }, use) => use({ server: edge.server, bypass: '<-loopback>' })
});
