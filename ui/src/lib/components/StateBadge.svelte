<script lang="ts">
	import { Badge } from '@hom3lab/tenant-kit-ui';
	import { stateLabel } from '../types.js';

	// The state is in the words: the design system's badge never carries a status colour.
	let { state }: { state: string } = $props();
</script>

<Badge data-testid="state-badge">{stateLabel(state)}</Badge>
