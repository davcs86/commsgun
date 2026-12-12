<!-- tenantkit: generated, do not edit -->
<script lang="ts">
	import { applyAction, deserialize } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import { UsersScreen } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../../lib/app.js';

	type Action = 'disable' | 'enable' | 'assign' | 'revoke' | 'unlink';

	// With JavaScript the callbacks post the actions; without it Disable and Enable post their forms and the answer
	// comes back as form. A sheet's answer reaches form too, so only this page's own actions are read from it.
	let { data, form } = $props();
	let busy = $state(false);
	let lockedOut = $state(false);
	let errors = $state<Partial<Record<Action, string>>>({});
	let unlinked = $state(false);

	const answer = $derived(
		form?.action === 'disable' || form?.action === 'enable' ? form : undefined
	);
	// Unlink without JavaScript: the question, a refusal or what went through.
	const unlinkAnswer = $derived(form?.action === 'unlink' ? form : undefined);

	async function send(action: Action, fields: Record<string, string>) {
		busy = true;
		lockedOut = false;
		errors = {};
		if (action === 'unlink') unlinked = false;
		try {
			const body = new FormData();
			for (const [name, value] of Object.entries(fields)) body.set(name, value);
			const res = await fetch(`?/${action}`, {
				method: 'POST',
				body,
				headers: { 'x-sveltekit-action': 'true' }
			});
			const result = deserialize<{ id: string }, { message?: string; lockedOut?: boolean }>(
				await res.text()
			);
			if (result.type === 'success') {
				await invalidateAll();
				if (action === 'unlink') unlinked = true;
			} else if (result.type === 'failure') {
				if (result.data?.lockedOut) lockedOut = true;
				else errors = { [action]: result.data?.message ?? 'The change failed' };
			} else if (result.type === 'error') {
				errors = { [action]: 'Something went wrong, try again' };
			} else await applyAction(result);
		} catch {
			errors = { [action]: 'The app cannot be reached, try again' };
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>Users · {appName}</title></svelte:head>

<!-- Add user and Reset password open their pages in a sheet (addUserHref, resetPasswordHref), so the
screen's own sheets and callbacks for them are unused. Change single sign-on opens its page in a
sheet too (relinkHref); Unlink single sign-on asks first, in a dialog or on this page. -->
<UsersScreen
	users={data.users}
	roles={data.roles}
	localAccounts={data.localAccounts}
	{busy}
	lockedOut={lockedOut || answer?.lockedOut === true || unlinkAnswer?.lockedOut === true}
	disableError={errors.disable ?? (answer?.action === 'disable' ? answer.message : undefined)}
	enableError={errors.enable ?? (answer?.action === 'enable' ? answer.message : undefined)}
	assignError={errors.assign}
	revokeError={errors.revoke}
	unlinkError={errors.unlink ?? unlinkAnswer?.message}
	{unlinked}
	confirmUnlink={unlinkAnswer?.confirm}
	unlinkedUsername={unlinkAnswer?.unlinked}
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
