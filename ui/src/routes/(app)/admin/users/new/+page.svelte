<!-- tenantkit: generated, do not edit -->
<script lang="ts">
	import { enhance, type SubmitFunction } from '$app/forms';
	import {
		Button,
		Checkbox,
		Field,
		Fieldset,
		FormActions,
		FormCancel,
		FormErrorSummary,
		FormFrame,
		Input,
		MIN_PASSWORD_LENGTH,
		Page,
		PageHeader,
		once,
		passwordProblems,
		savedAs,
		type FormError
	} from '@hom3lab/tenant-kit-ui';
	import { productName } from '../../../../../lib/app.js';

	// Add user: in a sheet over Users with JavaScript, this page without it. With JavaScript a blank username and a
	// blank, short or mismatched password are refused here, in the server's sentences, before anything is sent.
	let { data, form } = $props();

	const answer = $derived(form?.action === 'create' ? form : undefined);
	let password = $state('');
	let confirm = $state('');
	let username = $derived(answer?.username ?? '');
	// The server's refusals until the next submit, then this page's own.
	let errors = $derived<FormError[]>(answer?.errors ?? []);
	const fieldError = (field: string) => errors.find((e) => e.field === field)?.message;

	const saved = savedAs('User added');
	const submit: SubmitFunction = once((input) => {
		errors = passwordProblems(password, confirm);
		if (!username) errors = [{ field: 'username', message: 'Enter a username' }, ...errors];
		if (errors.length > 0) {
			input.cancel();
			return;
		}
		return saved(input);
	});
</script>

<FormFrame documentTitle="Add user · {productName}" {answer}>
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
		<FormErrorSummary {errors} />
		<Page.Columns>
			<Page.Main>
				<Field label="Username" id="username" error={fieldError('username')}>
					{#snippet children(control)}
						<Input
							{...control}
							name="username"
							autocomplete="off"
							autocapitalize="none"
							spellcheck={false}
							bind:value={username}
						/>
					{/snippet}
				</Field>
				<!-- The hint steps aside for the message, which says the same rule. -->
				<Field
					label="Password"
					id="password"
					hint={fieldError('password') ? undefined : `At least ${MIN_PASSWORD_LENGTH} characters`}
					error={fieldError('password')}
				>
					{#snippet children(control)}
						<Input
							{...control}
							name="password"
							type="password"
							autocomplete="new-password"
							bind:value={password}
						/>
					{/snippet}
				</Field>
				<Field label="Repeat the password" id="confirm" error={fieldError('confirm')}>
					{#snippet children(control)}
						<Input
							{...control}
							name="confirm"
							type="password"
							autocomplete="new-password"
							bind:value={confirm}
						/>
					{/snippet}
				</Field>
			</Page.Main>
			<Page.Aside>
				<Fieldset legend="Roles">
					{#each data.roles as { name, description } (name)}
						<Checkbox
							name="roles"
							value={name}
							{description}
							checked={answer?.roles?.includes(name) ?? false}
						>
							{name}
						</Checkbox>
					{/each}
				</Fieldset>
			</Page.Aside>
			<FormActions>
				<Button type="submit" size="lg">Add user</Button>
				<FormCancel href="/admin/users" />
			</FormActions>
		</Page.Columns>
	</form>
</FormFrame>
