<script lang="ts">
	import { enhance } from '$app/forms';
	import {
		Button,
		Checkbox,
		FormActions,
		FormCancel,
		FormErrorSummary,
		FormFrame,
		PageHeader,
		savedAs
	} from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../../../../lib/app.js';
	import ProviderFields from '../../../../../../lib/components/ProviderFields.svelte';
	import { editHref } from '../../../../../../lib/providers.js';
	import type { PageProps } from './$types';

	let { data, form }: Pick<PageProps, 'data' | 'form'> = $props();

	const title = $derived(`Edit ${data.provider.label}`);
	const errors = $derived(form?.errors ?? []);
</script>

<FormFrame documentTitle="{title} · {appName}" answer={form}>
	{#snippet chrome()}
		<PageHeader {title} back={{ href: '/providers', label: 'Providers' }} />
	{/snippet}
	<form
		method="POST"
		action={editHref(data.provider)}
		class="flex flex-col gap-3.5"
		novalidate
		use:enhance={savedAs('Provider changed')}
	>
		<FormErrorSummary {errors} />
		<ProviderFields
			type={data.type}
			types={[data.type]}
			values={form?.values ?? data.values}
			{errors}
			key={data.provider.usable ? 'kept' : 'unreadable'}
		/>
		<Checkbox
			name="enabled"
			description="A disabled provider gets no messages; those it sent are still followed."
			checked={form?.enabled ?? data.provider.enabled}
		>
			Enabled
		</Checkbox>
		<FormActions>
			<Button type="submit" size="lg">Save changes</Button>
			<FormCancel href="/providers" />
		</FormActions>
	</form>
</FormFrame>
