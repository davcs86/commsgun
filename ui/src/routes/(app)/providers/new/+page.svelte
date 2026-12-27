<script lang="ts">
	import { enhance } from '$app/forms';
	import {
		Button,
		FormActions,
		FormCancel,
		FormErrorSummary,
		FormFrame,
		PageHeader,
		RadioGroup,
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
		<RadioGroup.Root
			name="type"
			legend="Provider"
			value={chosen.value}
			onValueChange={(value) => (picked = value)}
		>
			{#each choices as c (c.value)}
				<RadioGroup.Item value={c.value} description={channelLabel(c.channel)}>
					{c.type.label}
				</RadioGroup.Item>
			{/each}
		</RadioGroup.Root>
		<ProviderFields type={chosen.type} types={data.types} {values} {errors} />
		<FormActions>
			<Button type="submit" size="lg">{ADD_PROVIDER}</Button>
			<FormCancel href="/providers" />
		</FormActions>
	</form>
</FormFrame>
