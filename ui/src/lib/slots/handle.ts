import type { Handle } from '@sveltejs/kit/hooks';

/**
 * The app's own server hook. The kit runs it on every request after it has read the session (event.locals.user) and
 * before it sends an anonymous visitor to /login: tenantkit.yaml's ui.public_paths name the app's paths reachable
 * without a session. This default passes each request on.
 */
export const handle: Handle = ({ event, resolve }) => resolve(event);
