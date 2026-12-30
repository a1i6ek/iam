<script lang="ts">
	import type { Snippet } from 'svelte';

	/** A page read or filled in, not scanned as a table is: its header, tabs and
	    form, one width in the middle. */
	let { children }: { children: Snippet } = $props();
</script>

<div class="container">
	{@render children()}
</div>

<style>
	.container {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		width: 100%;
		min-width: 0;
		max-width: var(--form-max-width);
		margin-inline: auto;
	}
</style>
