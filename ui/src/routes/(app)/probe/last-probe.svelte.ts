import { browser } from '$app/env';
import { refreshAll } from '$app/navigation';
import { page } from '$app/state';
import type { ProbeResult } from '../../../lib/probe.js';
import type { Channel } from '../../../lib/types.js';
import type { ActionData, PageData } from './$types';
import { reloadChoices } from './in-sheet.js';

/** A probe as it was sent. Another content is another probe, with a key of its own. */
export class Probe {
	/** A try had no answer, so nobody can tell whether the API has it. */
	lost = $state(false);
	/** What became of the last try; null while it is on its way. */
	result = $state.raw<ProbeResult | null>(null);
	#waiting: object | null = null;

	constructor(
		readonly by: string | undefined,
		readonly channel: Channel,
		readonly to: string,
		readonly key: string
	) {}

	/** Begins a try. What it returns takes the answer: false when a later or an accepted try has the say. */
	send(): (result: ProbeResult) => boolean {
		this.lost ||= this.#waiting !== null;
		this.result = null;
		const mine = (this.#waiting = {});
		return (result) => {
			const taken = result.kind === 'queued';
			if (taken ? !this.#waiting : this.#waiting !== mine) return false;
			this.#waiting = null;
			this.lost = !taken && (this.lost || result.kind === 'no_answer');
			this.result = result;
			return true;
		};
	}

	/** The API may have it, and has not said so. */
	get open(): boolean {
		return this.lost || this.#waiting !== null;
	}
}

class LastProbe {
	probe = $state.raw<Probe | null>(null);
	/** The newest choices: those a form opened with, then what an answer or Try again brought. */
	options = $state.raw<PageData['options']>({ ok: false, reason: 'error' });
	/** The result that a form on screen has told last. */
	told: ProbeResult | null = null;
	#attempts = 0;

	/** Another object even when nothing came: the alert is then a new one, which is announced again. */
	async tryAgain(inSheet: boolean): Promise<void> {
		// The page's data have no choices once the person has gone to another page.
		const got = inSheet
			? await reloadChoices(++this.#attempts)
			: await refreshAll().then(() => page.data as Partial<PageData>);
		this.options = { ...(got?.options ?? this.options) };
	}
}

const inBrowser = new LastProbe();

/** Forward opens a form with the data of whoever had it; the page under it knows who has signed in since. */
const somebodyElse = (by: string | undefined) => (page.data.user?.username ?? by) !== by;

/**
 * For a form that opens: the last probe, while its fate is unknown and it is this person's, or the one that `answer`
 * is about. It is kept in the open tab alone, and outlives the form and the page.
 */
export function lastProbe(data: PageData, answer: ActionData): LastProbe {
	// The server's module serves everybody.
	const last = browser ? inBrowser : new LastProbe();
	const by = data.username;
	last.options = answer?.options ?? data.options;
	if (answer?.values) {
		const { channel, to } = answer.values;
		last.probe = new Probe(by, channel, to, answer.key);
		last.probe.lost = answer.lost;
		last.probe.result = answer.result;
	} else if (!last.probe?.open || last.probe.by !== by || somebodyElse(by)) last.probe = null;
	return last;
}
