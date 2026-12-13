<script lang="ts">
	import { Alert } from '@hom3lab/tenant-kit-ui';
	import type { FailReason } from '../types.js';

	let { reason, retryHref }: { reason: FailReason; retryHref?: string } = $props();

	const MESSAGES: Record<FailReason, string> = {
		unavailable: 'The delivery API is not responding',
		error: 'The delivery API returned an error',
		not_found: 'Not found',
		forbidden: 'Your roles do not allow this'
	};
</script>

<Alert.Root variant="destructive">
	<Alert.Title>{MESSAGES[reason]}</Alert.Title>
	{#if retryHref && reason !== 'forbidden'}
		<Alert.Description>
			<a
				class="inline-flex min-h-(--target-min) items-center font-(--control-weight) text-primary-ink underline underline-offset-4"
				href={retryHref}
			>
				Retry
			</a>
		</Alert.Description>
	{/if}
</Alert.Root>
