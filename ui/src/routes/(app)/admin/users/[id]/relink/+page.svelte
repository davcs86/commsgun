<!-- tenantkit: generated, do not edit -->
<script lang="ts">
	import { enhance } from '$app/forms';
	import {
		Alert,
		Button,
		Field,
		FormCancel,
		FormFrame,
		Input,
		PageHeader,
		savedAs
	} from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../../../../lib/app.js';

	// Change single sign-on: in a sheet over Users with JavaScript, this page without it. It replaces the user's
	// identity at the provider with the new subject in one change; their roles stay.
	let { data, form } = $props();

	const answer = $derived(form?.action === 'relink' ? form : undefined);
	const title = $derived(`Change single sign-on for ${data.user.username}`);
</script>

<FormFrame documentTitle="{title} · {appName}">
	{#snippet chrome()}
		<PageHeader {title} back={{ href: '/admin/users', label: 'Users' }} />
	{/snippet}
	<form
		method="POST"
		action="/admin/users/{data.user.id}/relink"
		class="flex flex-col gap-3.5"
		novalidate
		use:enhance={savedAs(`Single sign-on changed for ${data.user.username}`)}
	>
		{#if answer?.message}
			<Alert.Root variant="destructive">
				<Alert.Description>{answer.message}</Alert.Description>
			</Alert.Root>
		{/if}
		<p>
			{data.user.username} keeps their roles and next signs in as the person the provider names with this
			subject.
		</p>
		<Field label="New subject" hint="The provider's subject for the person: their sso-sub">
			{#snippet children(control)}
				<Input
					{...control}
					name="subject"
					class="font-mono"
					autocomplete="off"
					autocapitalize="none"
					spellcheck={false}
					required
					value={answer?.subject ?? ''}
				/>
			{/snippet}
		</Field>
		<div class="grid grid-cols-[repeat(auto-fit,minmax(9.375rem,1fr))] gap-2">
			<Button type="submit" size="lg">Change single sign-on</Button>
			<FormCancel href="/admin/users" />
		</div>
	</form>
</FormFrame>
