<script lang="ts">
	import { page } from '$app/state';
	import { Button, PageHeader } from '@hom3lab/tenant-kit-ui';

	const title = $derived(page.status === 404 ? 'Not found' : 'Something went wrong');
</script>

<svelte:head><title>{title}</title></svelte:head>

<PageHeader
	{title}
	description={page.status === 404 ? 'No message has this id.' : 'Try again in a moment.'}
/>
<Button variant="outline" href="/messages">Back to messages</Button>
