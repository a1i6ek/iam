<script lang="ts">
	import type { Snippet } from 'svelte';
	import Badge from './Badge.svelte';
	import Breadcrumbs, { type Crumb } from './Breadcrumbs.svelte';

	type Props = {
		title: string;
		/** The pages above this one. */
		trail?: Crumb[];
		description?: string;
		count?: number;
		meta?: Snippet;
		secondary?: Snippet;
		actions?: Snippet;
	};

	let { title, trail = [], description, count, meta, secondary, actions }: Props = $props();
</script>

<header>
	{#if trail.length > 0}<Breadcrumbs {trail} />{/if}

	<div class="row">
		<div class="heading">
			<h1>{title}</h1>
			{#if count !== undefined}
				<Badge size="md" title="{count} in total">{count.toLocaleString()}</Badge>
			{/if}
			{@render meta?.()}
		</div>

		{#if secondary}<div class="actions">{@render secondary()}</div>{/if}
		{#if actions}<div class="actions">{@render actions()}</div>{/if}
	</div>

	{#if description}<p>{description}</p>{/if}
</header>

<style>
	header {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}

	.row,
	.heading,
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
		min-width: 0;
	}

	/* On a narrow screen what does not fit beside the title goes under it. */
	.heading {
		flex: 1 1 auto;
	}

	h1 {
		font: var(--font-heading-xl);
		letter-spacing: -0.01em;
		overflow-wrap: break-word;
	}

	p {
		max-width: 48rem;
		color: var(--color-text-hint);
	}
</style>
