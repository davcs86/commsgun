<!-- tenantkit: generated, do not edit -->
<script lang="ts">
	import { onDestroy } from 'svelte';
	import { applyAction } from '$app/forms';
	import { SENTENCES, UsersScreen, loadAgain, postAction, saveFailure, stillAt, toast, type SaveFailure } from '@hom3lab/tenant-kit-ui';
	import { productName } from '../../../../lib/app.js';

	type Action = 'disable' | 'enable' | 'assign' | 'revoke' | 'unlink';

	// With JavaScript the callbacks post the actions; without it Disable and Enable post their forms and the answer
	// comes back as form. A sheet's answer reaches form too, so only this page's own actions are read from it.
	let { data, form } = $props();
	let busy = $state(false);
	let lockedOut = $state(false);
	/** The user of the last change sent from here: a refusal is said in that user's row. */
	let about = $state<string>();
	let errors = $state<Partial<Record<Action, string | SaveFailure>>>({});
	let unlinked = $state(false);

	// Shown when no one is added here: the directory's groups, as the platform names them from the roles.
	const directoryNote =
		'People are added in the directory: put them in the group commsgun and in the group commsgun-<role> of each role they need. An operator then adds their account with the admin command create-external.';

	// The answer to a post without JavaScript, until a change is sent from here.
	const posted = $derived(about === undefined ? form : undefined);
	const answer = $derived(
		posted?.action === 'disable' || posted?.action === 'enable' ? posted : undefined
	);
	// Unlink without JavaScript: the question, a refusal or what went through.
	const unlinkAnswer = $derived(posted?.action === 'unlink' ? posted : undefined);

	let left = false;
	onDestroy(() => (left = true));

	/** An action's failure in the fixed words: only a role is said to be saved. */
	function words(action: Action, failure: SaveFailure): string | SaveFailure {
		if (failure.offer || failure.outcome === 'no-answer') return failure;
		if (action !== 'assign' && action !== 'revoke') {
			if (failure.outcome === 'offline') return SENTENCES.offline;
			if (failure.outcome === 'server-error') return SENTENCES.serverError;
		}
		return failure.sentence;
	}

	/** Posts the action and says whether the change is stored. */
	async function send(action: Action, fields: Record<string, string>): Promise<boolean> {
		busy = true;
		about = fields.id;
		lockedOut = false;
		errors = {};
		let username: string | undefined;
		if (action === 'unlink') {
			unlinked = false;
			username = data.users.find((u) => u.id === fields.id)?.username;
		}
		const online = navigator.onLine;
		const here = stillAt();
		const result = await postAction<{ id: string }, { message?: string; lockedOut?: boolean }>(
			`/admin/users?/${action}`,
			fields
		);
		try {
			const failure = saveFailure(result, online);
			const refused = result.type === 'failure' ? (result.data?.message ?? 'The change failed') : undefined;
			const error = failure ? words(action, failure) : refused;
			// Somebody who has left stays where they are, and a toast says what became of it: UsersScreen has its own for
			// Disable and Enable, whose Undo is also tapped on another page.
			const away = !(await here()) || left;
			// Without an answer the list shows what is stored.
			if (result.type === 'success' || failure?.outcome === 'no-answer') loadAgain();
			if (away) {
				if (error) toast.failure(error);
				else if (action === 'unlink') toast(`Single sign-on unlinked for ${username}`);
			} else if (result.type === 'failure' && result.data?.lockedOut) lockedOut = true;
			else if (error) errors = { [action]: error };
			else if (result.type === 'success') unlinked = action === 'unlink';
			else if (result.type === 'redirect') await applyAction(result);
		} finally {
			busy = false;
		}
		return result.type === 'success';
	}
</script>

<svelte:head><title>Users · {productName}</title></svelte:head>

<!-- Add user and Reset password open their pages in a sheet (addUserHref, resetPasswordHref), so the
screen's own sheets and callbacks for them are unused. Change single sign-on opens its page in a
sheet too (relinkHref); Unlink single sign-on asks first, in a dialog or on this page. -->
<UsersScreen
	users={data.users}
	roles={data.roles}
	localAccounts={data.localAccounts}
	{directoryNote}
	{busy}
	lockedOut={lockedOut || answer?.lockedOut === true || unlinkAnswer?.lockedOut === true}
	refusedId={about ?? answer?.id ?? unlinkAnswer?.id}
	disableError={errors.disable ?? (answer?.action === 'disable' ? answer.message : undefined)}
	enableError={errors.enable ?? (answer?.action === 'enable' ? answer.message : undefined)}
	assignError={errors.assign}
	revokeError={errors.revoke}
	unlinkError={errors.unlink ?? unlinkAnswer?.message}
	{unlinked}
	confirmUnlink={unlinkAnswer?.confirm}
	unlinkedUsername={unlinkAnswer?.unlinked}
	savedMessage={data.saved}
	toggled={answer && !answer.message && !answer.lockedOut
		? { id: answer.id, disabled: answer.action === 'disable' }
		: undefined}
	addUserHref="/admin/users/new"
	resetPasswordHref={(id) => `/admin/users/${id}/password`}
	onCreate={() => {}}
	onDisable={(id) => send('disable', { id })}
	onEnable={(id) => send('enable', { id })}
	onAssign={(grant) => send('assign', grant)}
	onRevoke={(grant) => send('revoke', grant)}
	onResetPassword={() => {}}
	onUnlink={(id) => send('unlink', { id, confirmed: 'yes' })}
	relinkHref={(id) => `/admin/users/${id}/relink`}
/>
