<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = { padded?: boolean; children: Snippet };

	let { padded = false, children }: Props = $props();
</script>

<div class="card" data-ground="card" class:padded>{@render children()}</div>

<style>
	.card {
		min-width: 0;
		border-radius: var(--radius-surface);
		background: var(--color-surface);
		box-shadow: var(--shadow-card);
	}

	.padded {
		padding: var(--space-4);
	}
</style>
