// tenantkit: generated, do not edit
import { fail, type RequestEvent } from '@sveltejs/kit';
import { toHttpError } from '@hom3lab/tenant-kit-server';
import { SENTENCES, passwordProblems } from '@hom3lab/tenant-kit-ui';
import { accountActions, shown, type AccountSection } from '../../../lib/account-sections.js';
import { server } from '../../../lib/server/api.js';
import { sections as tenantSections } from '../../../lib/slots/account.js';
import type { Actions, PageServerLoad } from './$types';

// The app's sections; a section of a kit before v1.4.2 has no actions or visible, and is shown to everyone.
const sections: AccountSection[] = tenantSections;

/** The account sections' data (lib/slots/account.ts) by id, for the sections the person sees: what each load returned. */
async function sectionData(event: Parameters<PageServerLoad>[0]): Promise<Record<string, unknown>> {
	const api = server().api.forRequest(event);
	const visible = shown(sections, await event.locals.user);
	return Object.fromEntries(await Promise.all(visible.map(async (s) => [s.id, await s.load?.(event, api)])));
}

// Each reason the single sign-on callback sends back here after a link, as the person reads it.
const LINK_MESSAGES: Record<string, string> = {
	already_linked: 'That single sign-on account is already linked to a user here.',
	no_access: 'That single sign-on account holds no role here.',
	last_manager:
		'Linking would leave no one able to manage users: that single sign-on account lacks the role that manages them.',
	session_ended: 'Your session ended, sign in again',
	unavailable: 'Single sign-on is not available right now, try again later',
	no_groups: 'Single sign-on did not say which groups you are in, so the account was not linked.',
	retry: 'That link was interrupted or replaced by another one. Link again.',
	failed: 'Linking failed, try again'
};

export const load: PageServerLoad = async (event) => {
	const { mode, offer } = server();
	const reason = event.url.searchParams.get('sso');
	return {
		passwordChange: offer.password,
		ssoLink: mode === 'both',
		// Whether the provider knows the person: never read from the address, which outlives an unlink.
		ssoAccountLinked: (await event.locals.user)?.ssoLinked ?? false,
		ssoLinkError:
			reason === null || reason === 'linked' ? undefined : (LINK_MESSAGES[reason] ?? LINK_MESSAGES.failed),
		sections: await sectionData(event)
	};
};

/** Change password: its answers carry section: 'password', beside saved, message and, by field, errors. */
async function changePassword(event: RequestEvent) {
	const form = await event.request.formData();
	const text = (name: string) => {
		const v = form.get(name);
		return typeof v === 'string' ? v : '';
	};
	const current = text('current');
	const next = text('next');
	// AccountScreen checks the same with JavaScript, before anything is sent.
	const problems = passwordProblems(next, text('confirm'));
	const errors = {
		current: current ? undefined : 'Enter your password',
		next: problems.find((p) => p.field === 'password')?.message,
		confirm: problems.find((p) => p.field === 'confirm')?.message
	};
	if (errors.current || errors.next || errors.confirm) {
		return fail(400, { errors, section: 'password' });
	}
	try {
		await server()
			.api.forRequest(event)
			.session.changePassword({ currentPassword: current, newPassword: next });
	} catch (e) {
		const err = toHttpError(e);
		// The new password's rule was checked above, so the refusal is about the current one.
		if (err.status === 400) {
			return fail(400, { errors: { current: 'The current password is wrong' }, section: 'password' });
		}
		const message =
			err.status === 504 ? `${err.body.message} ${SENTENCES.noAnswerPassword}` : err.body.message;
		return fail(err.status, { message, section: 'password' });
	}
	return { saved: true, section: 'password' };
}

// The password card's action is default, or password once a section has actions of its own (SvelteKit allows no
// default beside named actions); each section's is <id>.<name>.
export const actions: Actions = accountActions(
	sections,
	changePassword,
	(event) => server().api.forRequest(event),
	toHttpError
);
