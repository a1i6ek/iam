<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = {
		title: string;
		description?: string;
		open?: boolean;
		children: Snippet;
	};

	let { title, description, open = $bindable(false), children }: Props = $props();
</script>

<details class="disclosure" data-ground="card" bind:open>
	<summary>
		<span class="words">
			<strong>{title}</strong>
			{#if description}<span class="description">{description}</span>{/if}
		</span>
		<i class="ri-arrow-down-s-line" aria-hidden="true"></i>
	</summary>
	<div class="content">{@render children()}</div>
</details>

<style>
	details {
		border-radius: var(--radius-surface);
		background: var(--color-surface);
		box-shadow: var(--shadow-card);
	}

	summary {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		padding: var(--space-3) var(--space-4);
		border-radius: var(--radius-surface);
		list-style: none;
		cursor: pointer;
	}

	summary::-webkit-details-marker {
		display: none;
	}

	summary:hover {
		background: var(--vk-hover);
	}

	.words {
		display: flex;
		flex: 1;
		flex-direction: column;
		gap: var(--nudge-2);
		min-width: 0;
	}

	strong {
		font: var(--font-heading-sm);
	}

	.description {
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	i {
		color: var(--vk-icon-secondary);
		font-size: var(--field-icon-sm);
		transition: rotate var(--speed);
	}

	details[open] i {
		rotate: 180deg;
	}

	.content {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		padding: var(--space-4);
		border-top: var(--vk-border-width) solid var(--color-border);
	}
</style>
