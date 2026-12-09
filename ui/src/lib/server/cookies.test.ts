import type { Cookies } from '@sveltejs/kit';
import { describe, expect, it } from 'vitest';
import { OIDC_COOKIE, SESSION_COOKIE } from './constants';
import { deleteOidcCookie, setOidcCookie, setSessionCookie } from './cookies';

function recorder() {
	const sets: unknown[][] = [];
	const deletes: unknown[][] = [];
	const cookies = {
		set: (...args: unknown[]) => void sets.push(args),
		delete: (...args: unknown[]) => void deletes.push(args)
	} as unknown as Cookies;
	return { cookies, sets, deletes };
}

describe('cookie helpers', () => {
	it('sets the session cookie with its fixed attributes', () => {
		const r = recorder();
		setSessionCookie(r.cookies, 'tok', 60);
		expect(r.sets).toStrictEqual([
			[
				SESSION_COOKIE,
				'tok',
				{ path: '/', httpOnly: true, secure: true, sameSite: 'strict', maxAge: 60 }
			]
		]);
	});

	it('sets the OIDC transaction cookie with its fixed attributes', () => {
		const r = recorder();
		setOidcCookie(r.cookies, 'sealed', 600);
		expect(r.sets).toStrictEqual([
			[
				OIDC_COOKIE,
				'sealed',
				{ path: '/auth', httpOnly: true, secure: true, sameSite: 'lax', maxAge: 600 }
			]
		]);
	});

	it('deletes the OIDC transaction cookie on its path', () => {
		const r = recorder();
		deleteOidcCookie(r.cookies);
		expect(r.deletes).toStrictEqual([[OIDC_COOKIE, { path: '/auth' }]]);
	});
});
