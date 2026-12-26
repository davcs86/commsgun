// tenantkit: generated, do not edit
import { redirect } from '@sveltejs/kit';
import { sequence, type Handle, type ServerInit } from '@sveltejs/kit/hooks';
import { originGuard, sessionHandle } from '@hom3lab/tenant-kit-server';
import { readTheme, THEME_RESOLVE_SCRIPT } from '@hom3lab/tenant-kit-ui';
import { server } from './lib/server/api.js';
import { handle as tenantHandle } from './lib/slots/handle.js';

// Reachable without a session; elsewhere an anonymous visitor goes to /login, or gets 401 from the routes client code calls.
const PUBLIC = new Set([
	'/login',
	'/logout',
	'/healthz',
	'/healthz/api',
	'/favicon.ico',
	'/auth/login',
	'/auth/callback'
]);

const signedIn: Handle = async ({ event, resolve }) => {
	const path = event.url.pathname;
	if (!PUBLIC.has(path) && (await event.locals.user) === null) {
		// Client code fetches these: it is told 401, which it can tell from a page, instead of a redirect.
		if (path.startsWith('/api/') || path === '/offline/identity' || path === '/offline/outbox')
			return new Response(null, { status: 401 });
		redirect(303, toLogin(event.request.method, event.url));
	}
	return resolve(event);
};

// A page asked for with GET comes back after sign-in: /login's next, which the sign-in checks is a path of this app.
function toLogin(method: string, url: URL): string {
	const asked = url.pathname + url.search;
	return method === 'GET' && asked !== '/' ? `/login?next=${encodeURIComponent(asked)}` : '/login';
}

// The server renders the theme cookie into data-theme; the script first in <head> resolves auto before first paint.
const theme: Handle = ({ event, resolve }) => {
	const value = readTheme(event.request.headers.get('cookie') ?? '');
	return resolve(event, {
		transformPageChunk: ({ html }) =>
			html
				.replace('%theme%', value)
				.replace('<head>', `<head><script>${THEME_RESOLVE_SCRIPT}</script>`)
	});
};

let handler: Handle | undefined;

export const init: ServerInit = () => {
	server();
};

export const handle: Handle = (input) => {
	if (!handler) {
		const { env, api } = server();
		// The app's own handle (lib/slots/handle.ts) sees the session the kit read, before an anonymous visitor is sent
		// to /login.
		handler = sequence(originGuard(env.origin), sessionHandle(api), tenantHandle, signedIn, theme);
	}
	return handler(input);
};
