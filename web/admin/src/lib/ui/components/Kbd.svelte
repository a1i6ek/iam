<script lang="ts">
	import type { Snippet } from 'svelte';

	let { children }: { children: Snippet } = $props();
</script>

<kbd>{@render children()}</kbd>

<style>
	kbd {
		display: inline-block;
		min-width: 20px;
		padding: 0 var(--space-1);
		border: var(--vk-border-width) solid var(--vk-field-line);
		border-bottom-width: var(--nudge-2);
		border-radius: var(--radius-xs);
		background: var(--color-surface);
		color: var(--color-text-hint);
		font: var(--font-caption);
		font-family: var(--font-family-mono);
		text-align: center;
	}
</style>
