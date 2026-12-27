<script lang="ts">
	import {
		Field,
		Fieldset,
		Input,
		NativeSelect,
		isEmbed,
		type FormError
	} from '@hom3lab/tenant-kit-ui';
	import { onMount } from 'svelte';
	import type { ProviderValues } from '../providers.js';
	import type { ProviderType } from '../types.js';

	// The settings that Add and Edit provider share.
	let {
		type,
		types,
		values,
		errors,
		key = 'none'
	}: {
		type: ProviderType;
		/** The types a page without JavaScript may still change to: it shows the fields of each. */
		types: ProviderType[];
		values: ProviderValues;
		errors: FormError[];
		/** The key that is stored already: none for a new provider, or one that can no longer be read. */
		key?: 'none' | 'kept' | 'unreadable';
	} = $props();

	const embed = isEmbed();
	let hydrated = $state(false);
	onMount(() => {
		hydrated = true;
	});

	const shown = $derived(embed || hydrated ? [type] : types);
	const withDomain = $derived(shown.filter((t) => t.needsDomain));
	const only = $derived(
		withDomain.length < shown.length ? `Only for ${withDomain.map((t) => t.label).join(', ')}` : ''
	);
	const error = (field: string) => errors.find((e) => e.field === field)?.message;

	// The key each provider needs for delivery status as well; one that may only send still sends.
	const KEYS: Record<string, string> = {
		resend: 'Resend: a full access key. One with sending access alone can’t report deliveries.',
		mailgun: 'Mailgun: an account API key. A domain’s sending key can’t report deliveries.'
	};
	const keyHint = $derived(
		key === 'kept'
			? 'Leave it empty to keep the key in use'
			: key === 'unreadable'
				? 'The stored key can’t be read any more. Enter it again.'
				: shown.flatMap((t) => KEYS[t.name] ?? []).join(' ')
	);

	const REGIONS = [
		{ value: 'us', label: 'US · api.mailgun.net' },
		{ value: 'eu', label: 'EU · api.eu.mailgun.net' }
	];
	const LIMITS = [
		{ id: 'per_day', label: 'Messages a day' },
		{ id: 'per_month', label: 'Messages a month' },
		{ id: 'per_minute', label: 'Messages a minute' }
	] as const;
</script>

<Field label="Name" id="label" hint="Shown in the usage and with each message" error={error('label')}>
	{#snippet children(control)}
		<Input {...control} name="label" autocomplete="off" value={values.label} />
	{/snippet}
</Field>
{#if shown.some((t) => t.needsCredential)}
	<Field label="API key" id="credential" hint={keyHint || undefined} error={error('credential')}>
		{#snippet children(control)}
			<Input
				{...control}
				name="credential"
				type="password"
				autocomplete="off"
				autocapitalize="none"
				spellcheck={false}
			/>
		{/snippet}
	</Field>
{/if}
{#if withDomain.length > 0}
	<Field
		label="Sending domain"
		id="domain"
		hint={only || 'As the provider shows it, such as mg.example.com'}
		error={error('domain')}
	>
		{#snippet children(control)}
			<Input
				{...control}
				name="domain"
				inputmode="url"
				autocomplete="off"
				autocapitalize="none"
				spellcheck={false}
				value={values.domain}
			/>
		{/snippet}
	</Field>
	<Field label="Region" id="region" hint={only || undefined} error={error('region')}>
		{#snippet children(control)}
			<NativeSelect {...control} name="region" value={values.region || 'us'}>
				{#each REGIONS as r (r.value)}
					<option value={r.value}>{r.label}</option>
				{/each}
			</NativeSelect>
		{/snippet}
	</Field>
{/if}
<Fieldset
	legend="Limits"
	hint="Set one a day, one a month or both. commsgun counts only what it sends itself, in days and months of UTC."
>
	<div class="flex flex-col gap-3.5">
		{#each LIMITS as limit (limit.id)}
			<Field label={limit.label} id={limit.id} error={error(limit.id)}>
				{#snippet children(control)}
					<Input
						{...control}
						name={limit.id}
						inputmode="numeric"
						autocomplete="off"
						value={values[limit.id]}
					/>
				{/snippet}
			</Field>
		{/each}
	</div>
</Fieldset>
