<script lang="ts">
	import type { Snippet } from 'svelte';
	import BrandLogo from './BrandLogo.svelte';

	/** The header of an app, fixed across the window: the logo, the search in
	    the middle of the window whatever stands either side, and the rest. */
	type Props = {
		/** Where the logo leads, and what that link is called. */
		home: string;
		homeLabel: string;
		/** Before the logo, as a button for the menu under it. */
		before?: Snippet;
		search?: Snippet;
		end: Snippet;
	};

	let { home, homeLabel, before, search, end }: Props = $props();
</script>

<header class:tight={before}>
	{@render before?.()}

	<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- the caller resolves it -->
	<a class="home" href={home} aria-label={homeLabel}><BrandLogo height={30} /></a>

	{#if search}<div class="middle">{@render search()}</div>{/if}

	<div class="end">{@render end()}</div>
</header>

<style>
	header {
		--bar-inset: var(--space-4);

		position: fixed;
		top: 0;
		right: 0;
		left: 0;
		z-index: 20;
		display: flex;
		align-items: center;
		gap: var(--space-2);
		height: calc(var(--bar-height) + env(safe-area-inset-top));
		padding: env(safe-area-inset-top) calc(var(--bar-inset) + env(safe-area-inset-right)) 0
			calc(var(--bar-inset) + env(safe-area-inset-left));
		border-bottom: var(--vk-border-width) solid var(--color-border);
		background: var(--color-header);
	}

	header.tight {
		--bar-inset: var(--space-3);
	}

	.home {
		display: flex;
		flex: none;
		align-items: center;
		border-radius: var(--radius-xs);
		color: var(--color-text);
		text-decoration: none;
		transition: opacity var(--speed);
	}

	.home:hover {
		opacity: 0.72;
	}

	.home:focus-visible {
		outline: var(--nudge-2) solid var(--color-focus);
		outline-offset: var(--space-1);
	}

	.middle {
		display: flex;
		flex: 1;
		min-width: 0;
	}

	.end {
		display: flex;
		flex: none;
		align-items: center;
		gap: var(--nudge-2);
		margin-left: auto;
	}

	@media (min-width: 48rem) {
		header:not(.tight) {
			--bar-inset: var(--space-6);
		}

		.middle {
			position: absolute;
			left: 50%;
			width: min(26rem, 100% - 32rem);
			transform: translateX(-50%);
		}
	}
</style>
