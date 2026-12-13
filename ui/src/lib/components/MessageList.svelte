<script lang="ts">
	import { channelLabel, type Message } from '../types.js';
	import LocalTime from './LocalTime.svelte';
	import StateBadge from './StateBadge.svelte';

	let { items }: { items: Message[] } = $props();
</script>

{#if items.length === 0}
	<p
		class="rounded-(--radius-card-summary) border border-dashed p-5.5 text-center text-muted-foreground"
	>
		No messages match these filters
	</p>
{:else}
	<ul aria-label="Messages" class="flex flex-col rounded-(--radius-card-summary) border bg-card">
		{#each items as m (m.id)}
			<li class="border-b last:border-b-0">
				<a
					href="/messages/{encodeURIComponent(m.id)}"
					data-testid="message"
					class="flex min-h-15 flex-col gap-1 px-3.5 py-2.5 text-card-foreground hover:bg-accent"
				>
					<span class="flex flex-wrap items-center justify-between gap-2">
						<span class="flex items-center gap-2">
							<StateBadge state={m.state} />
							<span class="text-(length:--font-size-secondary) text-muted-foreground">
								{channelLabel(m.channel)}
							</span>
						</span>
						{#if m.createdAt}
							<span class="text-(length:--font-size-secondary) text-muted-foreground">
								<LocalTime iso={m.createdAt} compact />
							</span>
						{/if}
					</span>
					<span class="font-(--control-weight) wrap-anywhere">{m.recipient}</span>
					<span class="text-(length:--font-size-secondary) wrap-anywhere text-muted-foreground">
						{m.app} · from {m.sender} · {m.attempts}
						{m.attempts === 1 ? 'attempt' : 'attempts'}{m.errorType ? ` · ${m.errorType}` : ''}
					</span>
				</a>
			</li>
		{/each}
	</ul>
{/if}
