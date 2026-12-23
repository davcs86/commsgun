<script lang="ts">
	import { zoneName } from '../time.js';
	import { pageZone } from '../zone.svelte.js';

	const zone = pageZone();
</script>

<span data-testid="zone-name">{zoneName(zone.current)}</span>
