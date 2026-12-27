<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = { title: string; children: Snippet };

	let { title, children }: Props = $props();

	const uid = $props.id();
</script>

<section class="facts" data-ground="card" aria-labelledby="{uid}-title">
	<h2 id="{uid}-title">{title}</h2>
	<dl>{@render children()}</dl>
</section>

<style>
	.facts {
		border-radius: var(--radius-surface);
		background: var(--color-surface);
		box-shadow: var(--shadow-card);
	}

	h2 {
		padding: var(--space-4) var(--space-4) var(--space-1);
		font: var(--font-heading-md);
	}

	dl {
		display: flex;
		flex-direction: column;
		margin: 0;
		padding: var(--space-1) var(--space-4);
	}

	dl > :global(.fact + .fact) {
		border-top: var(--vk-border-width) solid var(--color-border);
	}
</style>
