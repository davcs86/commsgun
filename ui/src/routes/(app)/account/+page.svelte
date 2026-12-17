<!-- tenantkit: generated, do not edit -->
<script lang="ts">
	import { applyAction, deserialize } from '$app/forms';
	import { AccountScreen, Card } from '@hom3lab/tenant-kit-ui';
	import {
		namedActions,
		passwordForm,
		sectionForm,
		type AccountSection
	} from '../../../lib/account-sections.js';
	import { appName } from '../../../lib/app.js';
	import { sections as tenantSections } from '../../../lib/slots/account.js';

	// With JavaScript the callbacks post the action; without it the forms post and the answer comes back as form.
	let { data, form } = $props();
	// The app's sections the person sees (the server loaded data for those only).
	const sections: AccountSection[] = tenantSections;
	const shown = $derived(sections.filter((s) => s.id in data.sections));
	// Change password posts ?/password once a section has actions of its own, the default action otherwise.
	const passwordAction = namedActions(sections) ? '?/password' : undefined;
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
			const res = await fetch(`/account${passwordAction ?? ''}`, {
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
	saved={saved || passwordForm(form)?.saved === true}
	error={error ?? passwordForm(form)?.message}
	onChangePassword={changePassword}
	action={passwordAction}
	passwordChange={data.passwordChange}
	ssoLinkAvailable={data.ssoLink}
	ssoLinkBusy={linking}
	ssoLinked={data.ssoLinked}
	ssoLinkError={data.ssoLinkError}
	onLinkSso={linkSso}
	ssoLinkAction="/auth/link"
/>
<!-- The app's own sections (lib/slots/account.ts) the person sees, after the kit's, each given what its load returned
	and the answer of its own actions. -->
{#if shown.length > 0}
	<div class="mt-4 flex flex-col gap-4">
		{#each shown as section (section.id)}
			<Card.Root class="max-w-md">
				<Card.Header>
					<Card.Title>{section.title}</Card.Title>
				</Card.Header>
				<Card.Content>
					<section.component data={data.sections[section.id]} form={sectionForm(form, section.id)} />
				</Card.Content>
			</Card.Root>
		{/each}
	</div>
{/if}
