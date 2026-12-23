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
	key: randomUUID()
});

const STATUS: Partial<Record<ProbeResult['kind'], number>> = {
	invalid: 400,
	rate_limited: 429,
	stale: 409,
	unavailable: 503,
	no_answer: 503
};

export const actions: Actions = {
	default: async (event) => {
		const input = parseProbeInput(await event.request.formData());
		if (!input) {
			const result: ProbeResult = { kind: 'error' };
			return fail(400, { values: undefined, key: undefined, result, options: undefined });
		}
		const values = { channel: input.channel, to: input.to };
		if (!validDestination(input.channel, input.to)) {
			const result: ProbeResult = { kind: 'invalid', field: 'to' };
			return fail(400, { values, key: input.key, result, options: undefined });
		}
		const api = commsgun(event);
		try {
			// Idempotency-Key keys the probe; X-Forwarded-For carries the browser's address as its source.
			const res = await api.sendProbe(
				{
					channel: input.channel,
					to: input.to,
					expectedProvider: { name: input.provider ?? undefined }
				},
				{ headers: { 'idempotency-key': input.key, 'x-forwarded-for': event.getClientAddress() } }
			);
			const messageId = res.messageIds[0];
			if (!messageId) {
				const result: ProbeResult = { kind: 'no_answer' };
				return fail(503, { values, key: input.key, result, options: undefined });
			}
			const result: ProbeResult = { kind: 'queued', messageId, held: res.held };
			return { values, key: randomUUID(), result, options: undefined };
		} catch (err) {
			const result = refusedProbe(probeRefusal(err));
			// Options that changed are reloaded, so the form shows what the API now expects.
			const options =
				result.kind === 'stale'
					? await section('ListProbes', api.listProbes({}), probeOptions)
					: undefined;
			return fail(STATUS[result.kind] ?? 500, { values, key: input.key, result, options });
		}
	}
};
