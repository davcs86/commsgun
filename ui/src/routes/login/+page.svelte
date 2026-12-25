<!-- tenantkit: generated, do not edit -->
<script lang="ts">
	import { applyAction, deserialize } from '$app/forms';
	import { page } from '$app/state';
	import { LoginScreen, SENTENCES } from '@hom3lab/tenant-kit-ui';
	import { productName } from '../../lib/app.js';

	// With JavaScript the callbacks post the action; without it the forms post and the answer comes back as form.
	let { data, form } = $props();
	let busy = $state(false);
	let error = $state<string>();
	// Any status but a wrong password leaves the password as typed.
	let keepPassword = $state(false);
	// The page asked for (hooks.server.ts), passed on to the sign-in, which goes there only if it is this app's.
	const next = $derived(page.url.searchParams.get('next'));
	const query = $derived(next === null ? '' : `?${new URLSearchParams({ next })}`);

	async function signIn(credentials: { username: string; password: string }) {
		busy = true;
		error = undefined;
		keepPassword = true;
		try {
			const body = new FormData();
			body.set('username', credentials.username);
			body.set('password', credentials.password);
			const res = await fetch(`/login${query}`, {
				method: 'POST',
				body,
				headers: { 'x-sveltekit-action': 'true' }
			});
			const result = deserialize<Record<string, never>, { message?: string }>(await res.text());
			if (result.type === 'failure') {
				keepPassword = result.status !== 401;
				error = result.data?.message ?? 'Sign-in failed';
			} else if (result.type === 'error') error = SENTENCES.serverError;
			else await applyAction(result);
		} catch {
			error = navigator.onLine ? SENTENCES.serverError : SENTENCES.offline;
		} finally {
			busy = false;
		}
	}

	/** A full navigation: the provider's page replaces this one. */
	function signInWithSso() {
		busy = true;
		error = undefined;
		const form = document.createElement('form');
		form.method = 'POST';
		form.action = `/auth/login${query}`;
		document.body.append(form);
		form.submit();
	}
</script>

<svelte:head><title>Sign in · {productName}</title></svelte:head>

<LoginScreen
	appName={productName}
	{busy}
	error={error ?? form?.message ?? data.message}
	fieldErrors={form?.errors}
	username={form?.username}
	{keepPassword}
	passwordAvailable={data.offer.password}
	ssoAvailable={data.offer.sso}
	onSubmit={signIn}
	onSso={signInWithSso}
	ssoAction={`/auth/login${query}`}
/>
