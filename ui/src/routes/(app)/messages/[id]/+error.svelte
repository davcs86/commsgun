<script lang="ts">
	import { page } from '$app/state';
	import { Button, Page, PageHeader } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../../../../lib/app.js';
	import { messagesHref } from '../../../../lib/filters.js';

	const title = $derived(page.status === 404 ? 'Not found' : 'Something went wrong');
	const back = $derived(messagesHref(page.url.searchParams.get('list')));
</script>

<svelte:head><title>{title} · {appName}</title></svelte:head>

<Page.Root>
	<PageHeader
		{title}
		description={page.status === 404 ? 'No message has this id.' : 'Try again in a moment.'}
	/>
	<div><Button variant="outline" href={back}>Back to messages</Button></div>
</Page.Root>
