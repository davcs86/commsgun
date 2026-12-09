import type { Cookies } from '@sveltejs/kit';
import { OIDC_COOKIE, SESSION_COOKIE } from './constants.js';

// The attributes of spec 7.2 and the SSO spec; every route sets and clears these cookies only here.
export function setSessionCookie(cookies: Cookies, token: string, maxAge: number): void {
	cookies.set(SESSION_COOKIE, token, {
		path: '/',
		httpOnly: true,
		secure: true,
		sameSite: 'strict',
		maxAge
	});
}

export function setOidcCookie(cookies: Cookies, value: string, maxAge: number): void {
	cookies.set(OIDC_COOKIE, value, {
		path: '/auth',
		httpOnly: true,
		secure: true,
		sameSite: 'lax',
		maxAge
	});
}

export function deleteOidcCookie(cookies: Cookies): void {
	cookies.delete(OIDC_COOKIE, { path: '/auth' });
}
