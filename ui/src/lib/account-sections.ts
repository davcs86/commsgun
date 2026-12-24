// tenantkit: generated, do not edit
import {
	error,
	fail,
	isActionFailure,
	type Action,
	type Actions,
	type HttpError,
	type RequestEvent,
	type ServerLoadEvent
} from '@sveltejs/kit';
import type { Component } from 'svelte';
import type { Clients } from '@hom3lab/tenant-kit-server';

/** Who a section's visible decides for: the signed-in person's roles and permissions. */
export type AccountSectionUser = { roles: string[]; permissions: string[] };

/**
 * A section of the account page (lib/slots/account.ts): the kit draws it after its own, in a card titled title. Each
 * function here runs on the server, but this type's module reaches the browser too, so a section imports nothing
 * server-only ($lib/server): it calls the API through api.
 */
export type AccountSection = {
	/** Unique among the sections, letters, digits, _ and - only: keys the section's data, form and actions. */
	id: string;
	title: string;
	/** From 1280 px a section stands in the right column; 'main' puts it in the left one, under the kit's. */
	column?: 'main';
	/** Drawn in the card with what load returned as data, and as form the answer of one of its own actions only. */
	// eslint-disable-next-line @typescript-eslint/no-explicit-any -- each section declares its own data
	component: Component<{ data: any; form?: any }>;
	/** Runs for the account page, with the API's clients for the signed-in person. */
	load?: (event: ServerLoadEvent, api: Clients) => unknown;
	/**
	 * The section's form actions (kit v1.4.2), each posted as ?/<id>.<name>: a form in the section posts there. What one
	 * returns, or the data of its fail(), comes back as the section's form, with section: id added. httpError is the
	 * server package's toHttpError (kit v1.7.0): the status and the fixed words for a call of api that failed.
	 */
	actions?: Record<
		string,
		(event: RequestEvent, api: Clients, httpError: (err: unknown) => HttpError) => unknown
	>;
	/** Whether the person sees the section (kit v1.4.2); unset, everyone does. Hidden, its actions answer 404. */
	visible?: (user: AccountSectionUser) => boolean;
};

const NAME = /^[A-Za-z0-9_-]+$/;

/** The sections user sees. */
export function shown(sections: AccountSection[], user: AccountSectionUser | null): AccountSection[] {
	return sections.filter((s) => user !== null && (s.visible?.(user) ?? true));
}

/** Whether any section has actions: the password card then posts ?/password, as SvelteKit allows no default beside them. */
export const namedActions = (sections: AccountSection[]) =>
	sections.some((s) => Object.keys(s.actions ?? {}).length > 0);

/**
 * The account page's actions: the password card's as default, or as password once a section has actions, and each
 * section's as <id>.<name>, run only for a person who sees the section (404 otherwise) and answered with section: id.
 */
export function accountActions(
	sections: AccountSection[],
	password: Action | undefined,
	api: (event: RequestEvent) => Clients,
	httpError: (err: unknown) => HttpError
): Actions {
	const named: Actions = {};
	for (const section of sections) {
		for (const [name, action] of Object.entries(section.actions ?? {})) {
			if (!NAME.test(section.id) || !NAME.test(name)) {
				throw new Error(`account section ${section.id}: action ${name}: use letters, digits, _ and - only`);
			}
			named[`${section.id}.${name}`] = async (event) => {
				if (shown([section], await event.locals.user).length === 0) error(404, 'Not Found');
				const answer = await action(event, api(event), httpError);
				if (isActionFailure(answer)) {
					return fail(answer.status, { ...(answer.data as object | undefined), section: section.id });
				}
				return { ...(answer as object | undefined), section: section.id };
			};
		}
	}
	if (Object.keys(named).length === 0) return password ? { default: password } : {};
	return password ? { password, ...named } : named;
}

/** The page's form when it is the answer of section id's own action, else null. */
export function sectionForm(form: unknown, id: string): unknown {
	return (form as { section?: unknown } | null | undefined)?.section === id ? form : null;
}

type PasswordForm = {
	saved?: boolean;
	message?: string;
	/** What is wrong with each field. */
	errors?: { current?: string; next?: string; confirm?: string };
};

/** The page's form when it is the password card's answer: one with no section, or section password. */
export function passwordForm(form: unknown): PasswordForm | null {
	const section = (form as { section?: unknown } | null | undefined)?.section;
	return form && (section === undefined || section === 'password')
		? (form as PasswordForm)
		: null;
}
