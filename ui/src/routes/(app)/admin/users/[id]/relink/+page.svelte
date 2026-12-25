<!-- tenantkit: generated, do not edit -->
<script lang="ts">
	import { enhance } from '$app/forms';
	import {
		Button,
		Field,
		FormActions,
		FormCancel,
		FormErrorSummary,
		FormFrame,
		Input,
		PageHeader,
		savedAs
	} from '@hom3lab/tenant-kit-ui';
	import { productName } from '../../../../../../lib/app.js';

	// Change single sign-on: in a sheet over Users with JavaScript, this page without it. It replaces the user's
	// identity at the provider with the new subject in one change; their roles stay.
	let { data, form } = $props();

	const answer = $derived(form?.action === 'relink' ? form : undefined);
	const errors = $derived(answer?.errors ?? []);
	const title = $derived(`Change single sign-on for ${data.user.username}`);
</script>

<FormFrame documentTitle="{title} · {productName}" {answer}>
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
		<FormErrorSummary {errors} />
		<p class="wrap-anywhere">
			{data.user.username} keeps their roles and next signs in as the person the provider names with this
			subject.
		</p>
		<Field
			label="New subject"
			id="subject"
			hint="The id your sign-in provider gives this person (its sso-sub claim)"
			error={errors[0]?.message}
		>
			{#snippet children(control)}
				<Input
					{...control}
					name="subject"
					class="font-mono"
					autocomplete="off"
					autocapitalize="none"
					spellcheck={false}
					value={answer?.subject ?? ''}
				/>
			{/snippet}
		</Field>
		<FormActions>
			<Button type="submit" size="lg">Change single sign-on</Button>
			<FormCancel href="/admin/users" />
		</FormActions>
	</form>
</FormFrame>
