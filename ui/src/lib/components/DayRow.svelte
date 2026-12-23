<script lang="ts">
	import { Table } from '@hom3lab/tenant-kit-ui';

	// The heading of the rows of one day: the first row of a tbody of its own (scope="rowgroup").
	let { day, columns, class: className }: { day: string; columns: number; class?: string } =
		$props();
</script>

<Table.Row class={className}>
	<Table.Head
		scope="rowgroup"
		colspan={columns}
		class="bg-muted text-(length:--font-size-secondary-sm) font-(--control-weight) text-foreground"
	>
		{day}
	</Table.Head>
</Table.Row>
