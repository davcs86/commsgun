<!-- tenantkit: generated, do not edit -->
<script lang="ts">
	import { enhance, type SubmitFunction } from '$app/forms';
	import {
		Alert,
		Button,
		Checkbox,
		Field,
		FormCancel,
		FormFrame,
		Input,
		MIN_PASSWORD_LENGTH,
		PageHeader,
		passwordProblem,
		savedAs,
		type PasswordProblem
	} from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../../../lib/app.js';

	// Add user: in a sheet over Users with JavaScript, this page without it. With JavaScript a blank, short or
	// mismatched password is refused here, in the server's sentences, before anything is sent.
	let { data, form } = $props();

	const answer = $derived(form?.action === 'create' ? form : undefined);
	let password = $state('');
	let confirm = $state('');
	let problem = $state<PasswordProblem | null>(null);
	const refusal = $derived(problem ?? answer);
	const fieldError = (field: string) => (refusal?.field === field ? refusal.message : undefined);

	const saved = savedAs('User added');
	const submit: SubmitFunction = (input) => {
		problem = passwordProblem(password, confirm);
		if (problem) {
			input.cancel();
			return;
		}
		return saved(input);
	};
</script>

<FormFrame documentTitle="Add user · {appName}">
	{#snippet chrome()}
		<PageHeader title="Add user" back={{ href: '/admin/users', label: 'Users' }} />
	{/snippet}
	<form
		method="POST"
		action="/admin/users/new?/create"
		class="flex flex-col gap-3.5"
		novalidate
		use:enhance={submit}
	>
		{#if answer?.message && !answer.field}
			<Alert.Root variant="destructive">
				<Alert.Description>{answer.message}</Alert.Description>
			</Alert.Root>
		{/if}
		<Field label="Username" error={fieldError('username')}>
			{#snippet children(control)}
				<Input
					{...control}
					name="username"
					autocomplete="off"
					autocapitalize="none"
					spellcheck={false}
					required
					value={answer?.username ?? ''}
				/>
			{/snippet}
		</Field>
		<Field
			label="Password"
			hint="At least {MIN_PASSWORD_LENGTH} characters"
			error={fieldError('password')}
		>
			{#snippet children(control)}
				<Input
					{...control}
					name="password"
					type="password"
					autocomplete="new-password"
					required
					bind:value={password}
				/>
			{/snippet}
		</Field>
		<Field label="Repeat the password" error={fieldError('confirm')}>
			{#snippet children(control)}
				<Input
					{...control}
					name="confirm"
					type="password"
					autocomplete="new-password"
					required
					bind:value={confirm}
				/>
			{/snippet}
		</Field>
		<fieldset class="flex flex-col">
			<legend class="pb-1 text-(length:--font-size-secondary-sm) font-(--control-weight)">
				Roles
			</legend>
			{#each data.roles as role (role)}
				<Checkbox name="roles" value={role} checked={answer?.roles?.includes(role) ?? false}>
					{role}
				</Checkbox>
			{/each}
		</fieldset>
		<div class="grid grid-cols-[repeat(auto-fit,minmax(9.375rem,1fr))] gap-2">
			<Button type="submit" size="lg">Create user</Button>
			<FormCancel href="/admin/users" />
		</div>
	</form>
</FormFrame>
