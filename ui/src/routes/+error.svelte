<script lang="ts">
	import { refreshAll } from '$app/navigation';
	import { page } from '$app/state';
	import { ErrorScreen } from '@hom3lab/tenant-kit-ui';
	import { appName } from '../lib/app.js';
</script>

<!-- Every page's error, outside the shell. With the API down the session check fails before a page is chosen, and
     src/error.html is shown instead. -->
<ErrorScreen
	{appName}
	status={page.status}
	message={page.error?.message}
	onRetry={refreshAll}
/>
