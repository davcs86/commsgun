<script lang="ts">
	import { Alert } from '@hom3lab/tenant-kit-ui';
	import type { FailReason } from '../types.js';

	let {
		reason,
		what,
		cannot = 'read messages',
		retryHref,
		onretry,
		newestHref
	}: {
		reason: FailReason;
		/** What is missing from the page: "the totals". */
		what: string;
		/** What an account that is refused cannot do. */
		cannot?: string;
		retryHref: string;
		onretry?: (event: MouseEvent) => void;
		/** Where a list leads when the API refuses its page: the same request would only fail again. */
		newestHref?: string;
	} = $props();

	const refusedPage = $derived(reason === 'invalid' && newestHref !== undefined);
</script>

{#snippet action(text: string, href: string, onclick?: (event: MouseEvent) => void)}
	<a
		class="inline-flex min-h-(--target-min) items-center font-(--control-weight) text-primary-ink underline underline-offset-4"
		{href}
		{onclick}
	>
		{text}
	</a>
{/snippet}

{#if reason === 'forbidden'}
	<Alert.Root>
		<Alert.Description>
			Your account can sign in but cannot {cannot}. Ask an administrator for access.
		</Alert.Description>
	</Alert.Root>
{:else}
	<Alert.Root variant="destructive">
		<Alert.Description>
			<strong>Couldn't load {what}.</strong>
			{#if !refusedPage}Try again in a moment.{/if}
			<div>
				{#if refusedPage && newestHref}
					{@render action('Newest', newestHref)}
				{:else}
					{@render action('Try again', retryHref, onretry)}
				{/if}
			</div>
		</Alert.Description>
	</Alert.Root>
{/if}
