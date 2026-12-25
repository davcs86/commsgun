<!-- tenantkit: generated, do not edit -->
<script lang="ts">
	import { onDestroy } from 'svelte';
	import { applyAction } from '$app/forms';
	import { AccountScreen, Card, SENTENCES, loadAgain, postAction, saveFailure, stillAt, toast, type SaveFailure } from '@hom3lab/tenant-kit-ui';
	import {
		namedActions,
		passwordForm,
		sectionForm,
		type AccountSection
	} from '../../../lib/account-sections.js';
	import { productName } from '../../../lib/app.js';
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
	let error = $state<string | SaveFailure>();
	let fieldErrors = $state.raw<{ current?: string; next?: string; confirm?: string }>();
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
	let left = false;
	onDestroy(() => (left = true));

	async function changePassword(change: { current: string; next: string }) {
		busy = true;
		saved = false;
		error = fieldErrors = undefined;
		const online = navigator.onLine;
		const here = stillAt();
		const result = await postAction<{ saved: boolean }, { message?: string; errors?: typeof fieldErrors }>(
			`/account${passwordAction ?? ''}`,
			// AccountScreen reports a change only once the new password was entered twice the same.
			{ ...change, confirm: change.next }
		);
		try {
			const failure = saveFailure(result, online);
			const refused = result.type === 'failure' ? result.data?.errors : undefined;
			if (failure?.outcome === 'no-answer')
				error = { ...failure, sentence: `${failure.sentence} ${SENTENCES.noAnswerPassword}` };
			else if (failure) error = failure.offer ? failure : failure.sentence;
			else if (result.type === 'failure' && !refused) error = result.data?.message ?? 'The change failed';
			// Somebody who has left stays where they are, and a toast says what became of it.
			const away = !(await here()) || left;
			// The change signed the other devices out; without an answer the list shows what is stored.
			if (result.type === 'success' || failure?.outcome === 'no-answer') loadAgain();
			if (away) {
				if (refused) toast.failure({ title: 'Couldn’t save.', sentence: SENTENCES.notAccepted });
				else if (error) toast.failure(error);
				else toast('Password changed');
			} else if (result.type === 'success') saved = true;
			else if (refused) fieldErrors = refused;
			else if (!error) await applyAction(result);
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>Account · {productName}</title></svelte:head>

<AccountScreen
	user={data.user}
	{busy}
	saved={saved || passwordForm(form)?.saved === true}
	error={error ?? passwordForm(form)?.message}
	fieldErrors={fieldErrors ?? passwordForm(form)?.errors}
	onChangePassword={changePassword}
	action={passwordAction}
	passwordChange={data.passwordChange}
	ssoLinkAvailable={data.ssoLink}
	ssoLinkBusy={linking}
	ssoAccountLinked={data.ssoAccountLinked}
	ssoLinkError={data.ssoLinkError}
	onLinkSso={linkSso}
	ssoLinkAction="/auth/link"
>
	<!-- The app's own sections (lib/slots/account.ts) the person sees, after the kit's, each given what its load returned
	and the answer of its own actions: right, or left with column 'main'. -->
	{#snippet main()}{@render cards('main')}{/snippet}
	{#snippet aside()}{@render cards(undefined)}{/snippet}
</AccountScreen>

{#snippet cards(column: AccountSection['column'])}
	{#each shown.filter((s) => s.column === column) as section (section.id)}
		<Card.Root data-account-section={section.id}>
			<Card.Header>
				<Card.Title>{section.title}</Card.Title>
			</Card.Header>
			<Card.Content>
				<section.component data={data.sections[section.id]} form={sectionForm(form, section.id)} />
			</Card.Content>
		</Card.Root>
	{/each}
{/snippet}
