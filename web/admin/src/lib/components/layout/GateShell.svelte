<script lang="ts">
	import type { Snippet } from 'svelte';
	import { resolve } from '$app/paths';
	import { BRAND } from '#lib/brand.js';
	import { AppBar, Card, IconButton } from '#lib/ui/index.js';
	import ThemeToggle from './ThemeToggle.svelte';

	type Props = {
		title: string;
		description?: string;
		width?: 'sm' | 'md';
		/** A later step's way back to the first. */
		onback?: () => void;
		children: Snippet;
	};

	let { title, description, width = 'sm', onback, children }: Props = $props();
</script>

<AppBar home={resolve('/(panel)')} homeLabel="{BRAND.company}, admin panel">
	{#snippet end()}<ThemeToggle />{/snippet}
</AppBar>

<main>
	<div class={['column', width]}>
		<Card padded>
			<div class="content">
				<header data-back={onback ? '' : undefined}>
					{#if onback}
						<div class="back">
							<IconButton
								icon="ri-arrow-left-line"
								label="Back"
								variant="soft"
								rounded
								onclick={onback}
							/>
						</div>
					{/if}
					<h1>{title}</h1>
					{#if description}<p>{description}</p>{/if}
				</header>

				{@render children()}
			</div>
		</Card>
	</div>
</main>

<style>
	main {
		display: grid;
		place-items: center;
		min-height: 100dvh;
		padding: calc(var(--bar-height) + env(safe-area-inset-top) + var(--space-5)) var(--space-5)
			var(--space-5);
	}

	.column {
		width: 100%;
	}

	.sm {
		max-width: var(--auth-width);
	}

	.md {
		max-width: 28rem;
	}

	.content {
		display: flex;
		flex-direction: column;
		position: relative;
		gap: var(--space-5);
		padding: var(--space-2);
	}

	.content > :global(form) {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	header {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		text-align: center;
	}

	header[data-back] {
		padding-inline: calc(var(--control-height) + var(--space-1));
	}

	.back {
		position: absolute;
		top: 0;
		left: 0;
	}

	h1 {
		font: var(--font-heading-lg);
	}

	header p {
		color: var(--color-text-hint);
		font: var(--font-body-sm);
		text-wrap: pretty;
	}

	/* On a phone the page is the box, as on the sign-in pages. */
	@media (max-width: 47.99rem) {
		main {
			align-items: start;
			padding-inline: var(--space-4);
			background: var(--color-surface);
		}

		.column > :global(.card) {
			padding: 0;
			box-shadow: none;
		}

		.content {
			padding: var(--space-2) 0 0;
		}
	}
</style>
