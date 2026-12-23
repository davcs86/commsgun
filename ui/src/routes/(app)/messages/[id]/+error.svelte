<script lang="ts">
	import { page } from '$app/state';
	import { Button, PageHeader } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../../lib/app.js';
	import { messagesHref } from '../../../../lib/filters.js';

	const title = $derived(page.status === 404 ? 'Not found' : 'Something went wrong');
	const back = $derived(messagesHref(page.url.searchParams.get('list')));
</script>

<svelte:head><title>{title} · {appName}</title></svelte:head>

<div class="max-w-180 xl:mx-auto xl:w-230 xl:max-w-none">
	<PageHeader
		{title}
		description={page.status === 404 ? 'No message has this id.' : 'Try again in a moment.'}
	/>
	<Button variant="outline" href={back}>Back to messages</Button>
</div>
