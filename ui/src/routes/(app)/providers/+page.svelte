<script lang="ts">
	import { page } from '$app/state';
	import { applyAction } from '$app/forms';
	import {
		Alert,
		AlertDialog,
		Badge,
		Button,
		Card,
		Collapsible,
		DrawerHost,
		EmptyState,
		FormActions,
		Page,
		PageHeader,
		RowList,
		drawerRoutes,
		loadAgain,
		postAction,
		saveFailure,
		stillAt,
		toast
	} from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../lib/app.js';
	import ApiError from '../../../lib/components/ApiError.svelte';
	import { PermProviderManage } from '../../../lib/permissions.js';
	import { ADD_PROVIDER, describeProvider, editHref } from '../../../lib/providers.js';
	import { channelLabel, type Provider } from '../../../lib/types.js';

	let { data, form } = $props();

	const here = $derived(page.url.pathname);
	const list = $derived(data.providers.ok ? data.providers.data : null);
	const canManage = $derived(data.permissions.includes(PermProviderManage));
	const forms = drawerRoutes(
		import.meta.glob([
			'/src/routes/*/providers/new/+page.svelte',
			'/src/routes/*/providers/*/*/edit/+page.svelte'
		])
	);

	let deleting = $state.raw<Provider | null>(null);
	let busy = $state(false);
	let failed = $state<string>();
	/** Delete without JavaScript: the question it asks, or what it did. */
	const asked = $derived(
		form?.asks
			? list?.providers.find((p) => p.channel === form.channel && p.id === form.id)
			: undefined
	);

	function consequence(p: Provider): string {
		const others = list?.providers.some(
			(o) => o.id !== p.id && o.channel === p.channel && o.enabled
		);
		const channel = p.channel === 'email' ? 'email' : channelLabel(p.channel);
		const erased = 'Its key is erased, and messages it already sent are no longer followed.';
		if (!p.enabled || others) return erased;
		return `${erased} No other ${channel} provider is enabled, so messages are held until one is.`;
	}

	function ask(event: SubmitEvent, p: Provider) {
		event.preventDefault();
		failed = undefined;
		if (!busy) deleting = p;
	}

	async function remove() {
		if (busy || !deleting) return;
		const { channel, id, label } = deleting;
		busy = true;
		failed = undefined;
		const online = navigator.onLine;
		const arrived = stillAt();
		const result = await postAction<{ id: string }, { message?: string }>('/providers?/delete', {
			channel,
			id,
			confirmed: 'yes'
		});
		busy = false;
		const failure = saveFailure(result, online);
		const refused = result.type === 'failure' ? result.data?.message : undefined;
		const away = !(await arrived());
		if (result.type === 'success' || failure?.outcome === 'no-answer') loadAgain();
		if (result.type === 'success') {
			deleting = null;
			if (!away) toast(`${label} deleted`);
		} else if (away || failure?.offer) {
			deleting = null;
			toast.failure(failure ?? refused ?? 'The provider was not deleted.');
		} else if (result.type === 'redirect') await applyAction(result);
		else failed = failure?.sentence ?? refused ?? 'The provider was not deleted.';
	}
</script>

<svelte:head><title>Providers · {appName}</title></svelte:head>

{#snippet add()}
	<Button href="/providers/new" data-drawer={ADD_PROVIDER}>{ADD_PROVIDER}</Button>
{/snippet}

{#snippet problem(message: string | undefined)}
	{#if message}
		<Alert.Root variant="destructive">
			<Alert.Description><strong>Couldn’t delete.</strong> {message}</Alert.Description>
		</Alert.Root>
	{/if}
{/snippet}

{#snippet identity(p: Provider)}
	<input type="hidden" name="channel" value={p.channel} />
	<input type="hidden" name="id" value={p.id} />
{/snippet}

{#snippet parts(p: Provider)}
	{#each describeProvider(p, list?.types ?? []) as part (part)}<span>{part}</span>{/each}
{/snippet}

{#snippet state(p: Provider)}
	{#if !p.enabled}<Badge variant="outline">Disabled</Badge>{/if}
	{#if !p.usable}<Badge variant="outline">Key needed</Badge>{/if}
{/snippet}

<Page.Root>
	<PageHeader
		title="Providers"
		actions={canManage && list && list.providers.length > 0 ? add : undefined}
	/>
	{#if data.saved || form?.deleted}
		<Alert.Root>
			<Alert.Description>{form?.deleted ? 'Provider deleted' : data.saved}</Alert.Description>
		</Alert.Root>
	{/if}
	<Page.Main>
		{#if !data.providers.ok}
			<ApiError
				reason={data.providers.reason}
				what="the providers"
				cannot="see the providers"
				retryHref={here}
			/>
		{:else if list}
			{#if asked}
				<Card.Root role="group" aria-label="Delete {asked.label}?">
					<Card.Header>
						<Card.Title>Delete {asked.label}?</Card.Title>
						<Card.Description>{consequence(asked)}</Card.Description>
					</Card.Header>
					<Card.Content class="flex flex-col gap-3.5">
						{@render problem(form?.message)}
						<form method="POST" action="?/delete">
							{@render identity(asked)}
							<input type="hidden" name="confirmed" value="yes" />
							<FormActions>
								<Button type="submit" variant="destructive">Delete</Button>
								<Button href="/providers" variant="outline">Cancel</Button>
							</FormActions>
						</form>
					</Card.Content>
				</Card.Root>
			{/if}
			{#if list.providers.length === 0}
				<EmptyState
					title="No providers yet"
					description="Messages are held until a provider can send them."
				>
					{#if canManage}{@render add()}{/if}
				</EmptyState>
			{:else}
				<p class="text-muted-foreground">
					Messages go to these in turn. One that has reached a limit is left out until the limit
					resets. Every sender’s domain must be verified with each of them.
				</p>
				<RowList.Root aria-label="Providers">
					{#each list.providers as p (`${p.channel}/${p.id}`)}
						{#if canManage}
							<li>
								<Collapsible.Root row class="scroll-mt-4 scroll-mb-24 md:scroll-mb-4">
									<Collapsible.Trigger>
										<span class="flex flex-wrap items-center gap-2">
											<span class="min-w-0 flex-1 basis-40 wrap-anywhere">
												<span class="block text-(length:--font-size-body) font-(--control-weight)">
													{p.label}
												</span>
												<span
													class="flex flex-wrap gap-x-3 text-(length:--font-size-secondary) font-normal text-muted-foreground"
												>
													{@render parts(p)}
												</span>
											</span>
											{@render state(p)}
										</span>
									</Collapsible.Trigger>
									<Collapsible.Content class="flex flex-wrap gap-2">
										<Button
											variant="outline"
											href={editHref(p)}
											data-drawer="Edit {p.label}"
											aria-label="Edit {p.label}"
										>
											Edit
										</Button>
										<form
											method="POST"
											action="?/delete"
											class="contents"
											onsubmit={(e) => ask(e, p)}
										>
											{@render identity(p)}
											<Button
												type="submit"
												variant="outline"
												aria-label="Delete {p.label}"
												aria-haspopup="dialog"
											>
												Delete
											</Button>
										</form>
									</Collapsible.Content>
								</Collapsible.Root>
							</li>
						{:else}
							<RowList.Row title={p.label}>
								{#snippet detail()}{@render parts(p)}{/snippet}
								{@render state(p)}
							</RowList.Row>
						{/if}
					{/each}
				</RowList.Root>
			{/if}
		{/if}
	</Page.Main>
</Page.Root>

<AlertDialog.Root
	open={deleting !== null}
	onOpenChange={(open) => {
		if (!open) deleting = null;
	}}
>
	{#if deleting}
		<AlertDialog.Content>
			<AlertDialog.Header>
				<AlertDialog.Title>Delete {deleting.label}?</AlertDialog.Title>
				<AlertDialog.Description>{consequence(deleting)}</AlertDialog.Description>
			</AlertDialog.Header>
			{@render problem(failed)}
			<AlertDialog.Footer>
				<Button variant="destructive" aria-busy={busy} aria-disabled={busy} onclick={remove}>
					Delete
				</Button>
				<AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
			</AlertDialog.Footer>
		</AlertDialog.Content>
	{/if}
</AlertDialog.Root>

<DrawerHost routes={forms} />
