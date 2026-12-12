<!-- tenantkit: generated, do not edit -->
<script lang="ts">
	import { applyAction, deserialize } from '$app/forms';
	import { AccountScreen } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../lib/app.js';

	// With JavaScript the callbacks post the action; without it the forms post and the answer comes back as form.
	let { data, form } = $props();
	let busy = $state(false);
	let saved = $state(false);
	let error = $state<string>();
	let linking = $state(false);

	/** A full navigation: the provider asks the person to sign in again. */
	function linkSso() {
		linking = true;
		const form = document.createElement('form');
		form.method = 'POST';
		form.action = '/auth/link';
		document.body.append(form);
		form.submit();
	}

	async function changePassword(change: { current: string; next: string }) {
		busy = true;
		saved = false;
		error = undefined;
		try {
			const body = new FormData();
			body.set('current', change.current);
			body.set('next', change.next);
			// AccountScreen reports a change only once the new password was entered twice the same.
			body.set('confirm', change.next);
			const res = await fetch('/account', {
				method: 'POST',
				body,
				headers: { 'x-sveltekit-action': 'true' }
			});
			const result = deserialize<{ saved: boolean }, { message?: string }>(await res.text());
			if (result.type === 'success') saved = true;
			else if (result.type === 'failure') error = result.data?.message ?? 'The change failed';
			else if (result.type === 'error') error = 'Something went wrong, try again';
			else await applyAction(result);
		} catch {
			error = 'The app cannot be reached, try again';
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>Account · {appName}</title></svelte:head>

<AccountScreen
	user={data.user}
	{busy}
	saved={saved || form?.saved === true}
	error={error ?? form?.message}
	onChangePassword={changePassword}
	passwordChange={data.passwordChange}
	ssoLinkAvailable={data.ssoLink}
	ssoLinkBusy={linking}
	ssoLinked={data.ssoLinked}
	ssoLinkError={data.ssoLinkError}
	onLinkSso={linkSso}
	ssoLinkAction="/auth/link"
/>
