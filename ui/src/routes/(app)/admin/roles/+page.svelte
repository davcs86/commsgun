<!-- tenantkit: generated, do not edit -->
<script lang="ts">
	import { RolesScreen } from '@hom3lab/tenant-kit-ui';
	import { productName } from '../../../../lib/app.js';

	let { data } = $props();
</script>

<svelte:head><title>Roles · {productName}</title></svelte:head>

<RolesScreen roles={data.roles} />
