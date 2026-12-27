<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = {
		/** plain: inside a panel, whose edges it keeps. flush: rows from edge to
		    edge, in a flush panel. box: a frame of its own. */
		look?: 'plain' | 'flush' | 'box';
		label?: string;
		children: Snippet;
	};

	let { look = 'plain', label, children }: Props = $props();
</script>

<ul class={look} aria-label={label}>{@render children()}</ul>

<style>
	ul {
		display: flex;
		flex-direction: column;
		width: 100%;
		min-width: 0;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	ul > :global(li) {
		--row-pad: var(--space-3) 0;

		border-bottom: var(--vk-border-width) solid var(--color-border);
	}

	ul > :global(li:last-child) {
		border-bottom: 0;
	}

	.plain > :global(li:first-child) {
		--row-pad: 0 0 var(--space-3);
	}

	.plain > :global(li:last-child) {
		--row-pad: var(--space-3) 0 0;
	}

	.plain > :global(li:only-child) {
		--row-pad: 0;
	}

	.flush > :global(li),
	.box > :global(li) {
		--row-pad: var(--space-3) var(--space-4);
	}

	.box {
		overflow: hidden;
		border: var(--vk-border-width) solid var(--color-border);
		border-radius: var(--radius-lg);
	}
</style>
