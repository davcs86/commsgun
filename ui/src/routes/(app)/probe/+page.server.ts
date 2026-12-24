import { randomUUID } from 'node:crypto';
import { fail } from '@sveltejs/kit';
import {
	parseProbeInput,
	refusedProbe,
	validDestination,
	type ProbeResult
} from '../../../lib/probe.js';
import { commsgun, probeOptions, probeRefusal, section } from '../../../lib/server/commsgun.js';
import type { Actions, PageServerLoad } from './$types';

// The key of the next submission; a refused one keeps its key, so sending it again is the same probe.
export const load: PageServerLoad = async (event) => ({
	options: await section('ListProbes', commsgun(event).listProbes({}), probeOptions),
	key: randomUUID(),
	// Who opens the form: the layout's data may still be those of the person before.
	username: (await event.locals.user)?.username
});

const STATUS: Partial<Record<ProbeResult['kind'], number>> = {
	invalid: 400,
	rate_limited: 429,
	stale: 409,
	unavailable: 503,
	no_answer: 504
};

export const actions: Actions = {
	default: async (event) => {
		const input = parseProbeInput(await event.request.formData());
		if (!input) {
			const result: ProbeResult = { kind: 'error' };
			return fail(400, {
				values: undefined,
				key: undefined,
				lost: false,
				result,
				options: undefined
			});
		}
		const values = { channel: input.channel, to: input.to };
		let { key, lost } = input;
		if (!validDestination(input.channel, input.to)) {
			const result: ProbeResult = { kind: 'invalid', field: 'to' };
			return fail(400, { values, key, lost, result, options: undefined });
		}
		const api = commsgun(event);
		// Idempotency-Key keys the probe; X-Forwarded-For carries the browser's address as its source.
		const send = () =>
			api.sendProbe(
				{
					channel: input.channel,
					to: input.to,
					expectedProvider: { name: input.provider ?? undefined }
				},
				{ headers: { 'idempotency-key': key, 'x-forwarded-for': event.getClientAddress() } }
			);
		try {
			const res = await send().catch((err) => {
				if (probeRefusal(err).name !== 'idempotency_conflict') throw err;
				// Another content than the one the key was used for, so another probe: an edit without JavaScript.
				key = randomUUID();
				lost = false;
				return send();
			});
			const messageId = res.messageIds[0];
			if (!messageId) {
				const result: ProbeResult = { kind: 'no_answer' };
				return fail(504, { values, key, lost: true, result, options: undefined });
			}
			const result: ProbeResult = { kind: 'queued', messageId, held: res.held };
			return { values, key: randomUUID(), lost: false, result, options: undefined };
		} catch (err) {
			const result = refusedProbe(probeRefusal(err));
			// Options that changed are reloaded, so the form shows what the API now expects.
			const options =
				result.kind === 'stale'
					? await section('ListProbes', api.listProbes({}), probeOptions)
					: undefined;
			lost ||= result.kind === 'no_answer';
			return fail(STATUS[result.kind] ?? 500, { values, key, lost, result, options });
		}
	}
};
