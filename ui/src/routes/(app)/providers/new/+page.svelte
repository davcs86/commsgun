<script lang="ts">
	import { enhance } from '$app/forms';
	import {
		Button,
		Field,
		FormActions,
		FormCancel,
		FormErrorSummary,
		FormFrame,
		NativeSelect,
		PageHeader,
		savedAs
	} from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../../lib/app.js';
	import ProviderFields from '../../../../lib/components/ProviderFields.svelte';
	import { ADD_PROVIDER, typeChoices, type ProviderValues } from '../../../../lib/providers.js';
	import { channelLabel } from '../../../../lib/types.js';
	import type { PageProps } from './$types';

	let { data, form }: Pick<PageProps, 'data' | 'form'> = $props();

	const choices = $derived(typeChoices(data.types));
	let picked = $derived(form?.choice);
	const chosen = $derived(choices.find((c) => c.value === picked) ?? choices[0]);
	const values = $derived<ProviderValues>(
		form?.values ?? {
			label: '',
			domain: '',
			region: '',
			per_minute: String(data.defaultPerMinute),
			per_day: '',
			per_month: ''
		}
	);
	const errors = $derived(form?.errors ?? []);
</script>

<FormFrame documentTitle="{ADD_PROVIDER} · {appName}" answer={form}>
	{#snippet chrome()}
		<PageHeader title={ADD_PROVIDER} back={{ href: '/providers', label: 'Providers' }} />
	{/snippet}
	<form
		method="POST"
		action="/providers/new"
		class="flex flex-col gap-3.5"
		novalidate
		use:enhance={savedAs('Provider added')}
	>
		<FormErrorSummary {errors} />
		<Field label="Provider" id="type">
			{#snippet children(control)}
				<NativeSelect
					{...control}
					name="type"
					bind:value={() => chosen.value, (value) => (picked = value)}
				>
					{#each choices as c (c.value)}
						<option value={c.value}>{c.type.label} · {channelLabel(c.channel)}</option>
					{/each}
				</NativeSelect>
			{/snippet}
		</Field>
		<ProviderFields type={chosen.type} types={data.types} {values} {errors} />
		<FormActions>
			<Button type="submit" size="lg">{ADD_PROVIDER}</Button>
			<FormCancel href="/providers" />
		</FormActions>
	</form>
</FormFrame>
