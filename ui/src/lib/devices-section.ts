// tenantkit: generated, do not edit
import { timestampDate, type Timestamp } from '@bufbuild/protobuf/wkt';
import { fail, type HttpError } from '@sveltejs/kit';
import type { Clients } from '@hom3lab/tenant-kit-server';
import { DevicesSection } from '@hom3lab/tenant-kit-ui';
import type { AccountSection } from './account-sections.js';

const iso = (at: Timestamp | undefined) => (at ? timestampDate(at).toISOString() : '');

/** Ends one of the person's sessions; one that is gone already is as good as ended. */
async function end(sessionId: string, api: Clients, httpError: (err: unknown) => HttpError) {
	try {
		await api.session.revokeSession({ sessionId });
	} catch (err) {
		if (httpError(err).status !== 404) throw err;
	}
}

/**
 * The kit's section of signed-in devices, for sections in lib/slots/account.ts: the person sees and ends their own
 * sessions only, which the API checks. DevicesSection posts to its two actions by name, so its id stays devices.
 */
export const devicesSection: AccountSection = {
	id: 'devices',
	title: 'Signed-in devices',
	component: DevicesSection,
	load: async (_event, api) => {
		try {
			const { sessions } = await api.session.listSessions({});
			return {
				devices: sessions.map((s) => ({
					id: s.id,
					label: s.deviceLabel,
					current: s.current,
					createdAt: iso(s.createdAt),
					lastSeenAt: iso(s.lastSeenAt)
				}))
			};
		} catch {
			// The section says so, and the rest of Account stays.
			return { devices: null };
		}
	},
	actions: {
		signout: async (event, api, httpError) => {
			const form = await event.request.formData();
			try {
				await end(String(form.get('id')), api, httpError);
			} catch (err) {
				const { status, body } = httpError(err);
				return fail(status, { message: body.message });
			}
			return { signedOut: String(form.get('name')) };
		},
		// Asked first: with JavaScript in a dialog, which posts confirmed=yes; without it, on the page that comes back.
		signout_others: async (event, api, httpError) => {
			if ((await event.request.formData()).get('confirmed') !== 'yes') return { confirm: true };
			try {
				const { sessions } = await api.session.listSessions({});
				for (const s of sessions) if (!s.current) await end(s.id, api, httpError);
			} catch (err) {
				const { status, body } = httpError(err);
				return fail(status, { message: body.message, confirm: true });
			}
			return { signedOut: true };
		}
	}
};
