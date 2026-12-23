<script lang="ts">
	import RotateCwIcon from '@lucide/svelte/icons/rotate-cw';
	import { onMount } from 'svelte';
	import { goto, invalidateAll } from '$app/navigation';
	import { page } from '$app/state';
	import { Button, FormSheet, PageHeader } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../lib/app.js';
	import ApiError from '../../lib/components/ApiError.svelte';
	import Breakdown from '../../lib/components/Breakdown.svelte';
	import ListControls from '../../lib/components/ListControls.svelte';
	import OutcomeChart from '../../lib/components/OutcomeChart.svelte';
	import PauseAlert from '../../lib/components/PauseAlert.svelte';
	import ProviderUsage from '../../lib/components/ProviderUsage.svelte';
	import StatTiles from '../../lib/components/StatTiles.svelte';
	import { CONNECTION_TIMEOUT_MS, REFRESH_INTERVAL_MS } from '../../lib/constants.js';
	import { rangeText, toSearchParams } from '../../lib/filters.js';
	import { shortTime } from '../../lib/time.js';
	import { errorLabel, type Stats } from '../../lib/types.js';
	import { pageZone } from '../../lib/zone.svelte.js';
	import ProbePage from './probe/+page.svelte';
	import type { ActionData } from './probe/$types';
	import { openProbe, probeData, PROBE_TITLE, type ProbeSheet } from './probe/sheet.js';

	let { data } = $props();

	const zone = pageZone();
	const here = $derived(page.url.pathname + page.url.search);
	const messagesHref = $derived(`/messages?${toSearchParams(data.filters)}`);
	const forbidden = $derived(!data.stats.ok && data.stats.reason === 'forbidden');
	const sheet = $derived(openProbe());
	let answer = $state.raw<ActionData>(null);
	let editing = $state(false);
	let busy = $state(false);
	let running: Promise<void> | undefined;
	let left = false;
	// Why the last refresh kept the numbers of `loaded`; a later answer has another time and ends it.
	let trouble = $state.raw<{ loaded: Date; checked: Date; text: string } | null>(null);
	const failed = $derived(trouble?.loaded === data.now ? trouble : null);
	const shows = $derived.by(() => {
		const range = rangeText(data.filters, data.now, zone.current);
		const at = shortTime(data.now, failed?.checked ?? data.now, zone.current);
		return `${range}${data.stats.ok ? ` · updated ${at}` : ''}${failed ? '.' : ''}`;
	});

	onMount(() => {
		const timer = setInterval(() => {
			if (document.visibilityState !== 'visible' || editing || sheet) return;
			refresh();
		}, REFRESH_INTERVAL_MS);
		return () => {
			left = true;
			clearInterval(timer);
		};
	});

	async function pressed(e: MouseEvent) {
		e.preventDefault();
		if (busy) return;
		busy = true;
		await refresh();
		busy = false;
	}

	const refresh = () => (running ??= reload().finally(() => (running = undefined)));

	// A reload that fails replaces the page with the error page, so the connection and the session are tried first.
	async function reload() {
		const loaded = data.now;
		const text = await unreachable();
		if (text) trouble = { loaded, checked: new Date(), text };
		// A reload closes a sheet, and by now one may be open, here or on the page the person went to.
		else if (!left && !editing && !sheet) await invalidateAll();
	}

	async function unreachable(): Promise<string | null> {
		try {
			const res = await fetch('/account', {
				method: 'HEAD',
				cache: 'no-store',
				signal: AbortSignal.timeout(CONNECTION_TIMEOUT_MS)
			});
			return res.status >= 500 ? 'The server is not responding.' : null;
		} catch {
			return 'No connection.';
		}
	}

	/** The messages that a row of the breakdown counts: its app, in the whole bars the API counted. */
	function appHref(stats: Stats, app: string): string {
		const [from, to] = [new Date(stats.from), new Date(stats.to)];
		return `/messages?${toSearchParams({ ...data.filters, range: 'custom', from, to, app })}`;
	}

	async function inSheet(e: MouseEvent) {
		if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey)
			return;
		const a = e.currentTarget as HTMLAnchorElement;
		e.preventDefault();
		if (e.detail > 1) return; // The second click of a double one.
		const data = await probeData(a.href);
		if (!data) return goto(a.href);
		// A new probe, unless the last one may have been sent: its key keeps that one from being sent twice.
		if (answer?.result.kind !== 'no_answer') answer = null;
		const probe: ProbeSheet = { data };
		await goto(a.href, { state: { probe } as App.PageState, shallow: true });
	}
</script>

<svelte:head><title>Overview · {appName}</title></svelte:head>

<div
	class="grid max-w-180 grid-cols-1 gap-4.5 xl:mx-auto xl:w-230 xl:max-w-none xl:grid-cols-2 xl:gap-x-6"
>
	<div class="flex min-w-0 flex-col gap-4.5 xl:col-span-2">
		<div class="flex flex-col gap-1">
			<PageHeader title="Overview" class="items-center gap-2 pb-0">
				{#snippet actions()}
					{#if !forbidden}
						<Button
							variant="outline"
							size="icon"
							href={here}
							onclick={pressed}
							aria-label="Refresh"
							aria-busy={busy}
							disabled={busy}
						>
							<RotateCwIcon aria-hidden="true" class={busy ? 'motion-safe:animate-spin' : ''} />
						</Button>
					{/if}
					{#if data.canProbe}
						<Button variant="outline" href="/probe" data-drawer={PROBE_TITLE} onclick={inSheet}>
							Send probe
						</Button>
					{/if}
				{/snippet}
			</PageHeader>
			{#if !forbidden}
				<p class="text-(length:--font-size-secondary) text-muted-foreground" data-testid="shows">
					{shows}
					<!-- Always rendered: a live region that appears together with its text is not announced. -->
					<span role="status" class="font-(--control-weight) text-foreground">{failed?.text}</span>
				</p>
			{/if}
		</div>
		{#if forbidden}
			<ApiError reason="forbidden" what="the overview" retryHref={here} />
		{:else}
			{#if data.overview.ok}<PauseAlert providers={data.overview.data.providers} />{/if}
			<ListControls filters={data.filters} facets={data.facets} bind:editing />
			{#if !data.stats.ok && !data.overview.ok}
				<ApiError reason={data.stats.reason} what="the overview" retryHref={here} />
			{/if}
		{/if}
	</div>
	{#if data.stats.ok || data.overview.ok}
		<div class="flex min-w-0 flex-col gap-4.5">
			{#if data.stats.ok}
				<StatTiles totals={data.stats.data.totals} />
				<OutcomeChart stats={data.stats.data} now={data.now} />
			{:else}
				<ApiError reason={data.stats.reason} what="the totals" retryHref={here} />
			{/if}
			<Button variant="outline" href={messagesHref} class="self-start">View messages</Button>
		</div>
		<div class="flex min-w-0 flex-col gap-4.5">
			{#if data.overview.ok}
				<ProviderUsage providers={data.overview.data.providers} />
			{:else}
				<ApiError reason={data.overview.reason} what="the provider usage" retryHref={here} />
			{/if}
			{#if data.stats.ok}
				{@const stats = data.stats.data}
				<Breakdown
					title="Errors by type"
					description="Failed attempts, and messages that bounced, expired or drew a complaint"
					rows={stats.byErrorType}
					label={errorLabel}
				/>
				<!-- With an error type the overview counts final errors, and the list also finds earlier ones. -->
				<Breakdown
					title="Messages by app"
					description="Accepted in this range, sent or not"
					rows={stats.byApp}
					href={data.filters.errorType ? undefined : (app) => appHref(stats, app)}
				/>
			{/if}
		</div>
	{/if}
	<p
		class="text-(length:--font-size-meta) wrap-anywhere text-muted-foreground xl:col-span-2"
	>
		Signed in as {data.user.username}
	</p>
</div>

{#if sheet}
	<FormSheet title={PROBE_TITLE} open onClose={() => history.back()}>
		<ProbePage data={sheet.data as never} form={null} bind:answer />
	</FormSheet>
{/if}
