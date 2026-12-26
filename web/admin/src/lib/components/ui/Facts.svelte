<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = { title: string; children: Snippet };

	let { title, children }: Props = $props();

	const uid = $props.id();
</script>

<section
	class="facts bg-card text-card-foreground ring-foreground/10 rounded-xl ring-1"
	aria-labelledby="{uid}-title"
>
	<h2 id="{uid}-title">{title}</h2>
	<dl>{@render children()}</dl>
</section>

<style>
	h2 {
		font: var(--font-heading-sm);
		font-weight: var(--font-weight-medium);
		margin: 0;
		padding: var(--space-3) var(--space-4);
		border-bottom: 1px solid var(--color-border);
		color: var(--color-text);
	}

	dl {
		display: flex;
		flex-direction: column;
		margin: 0;
		padding: var(--space-1) var(--space-4);
	}

	dl > :global(.fact + .fact) {
		border-top: 1px solid var(--color-border);
	}
</style>
