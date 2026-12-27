<script lang="ts">
	import type { Snippet } from 'svelte';
	import Skeleton from './Skeleton.svelte';

	/** What is loaded again in place. While it is, a skeleton lies over it and
	    it keeps its room: nothing on the page moves, and nothing is redrawn. */
	type Props = {
		loading: boolean;
		lines?: number;
		/** Inside a flush panel, which has no padding of its own. */
		padded?: boolean;
		/** Drawn over it in place of the lines. */
		skeleton?: Snippet;
		children: Snippet;
	};

	let { loading, lines = 4, padded = false, skeleton, children }: Props = $props();
</script>

<div class="loadable" aria-busy={loading}>
	<div class="content" class:covered={loading} inert={loading}>{@render children()}</div>
	{#if loading}
		<div class="cover" class:padded>
			{#if skeleton}{@render skeleton()}{:else}<Skeleton {lines} />{/if}
		</div>
	{/if}
</div>

<style>
	.loadable {
		position: relative;
	}

	.content {
		transition: opacity var(--speed);
	}

	.covered {
		opacity: 0;
	}

	.cover {
		position: absolute;
		inset: 0;
		overflow: hidden;
		animation: cover-in var(--speed) ease-out;
	}

	.padded {
		padding: var(--space-4);
	}

	@keyframes cover-in {
		from {
			opacity: 0;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.content {
			transition: none;
		}

		.cover {
			animation: none;
		}
	}
</style>
