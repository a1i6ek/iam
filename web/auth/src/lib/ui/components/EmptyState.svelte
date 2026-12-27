<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { IconName } from '../lib/icon';

	type Props = {
		icon: IconName;
		title: string;
		size?: 'md' | 'lg';
		children?: Snippet;
		actions?: Snippet;
	};

	let { icon, title, size = 'md', children, actions }: Props = $props();
</script>

<div class={['empty', size]}>
	<i class={icon} aria-hidden="true"></i>
	<strong>{title}</strong>
	{#if children}<div class="words">{@render children()}</div>{/if}
	{#if actions}<div class="actions">{@render actions()}</div>{/if}
</div>

<style>
	.empty {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-2);
		padding: var(--space-6) var(--space-4);
		text-align: center;
	}

	.lg {
		padding: calc(2 * var(--space-6)) var(--space-4);
	}

	i {
		margin-bottom: var(--space-1);
		color: var(--vk-icon-secondary);
		font-size: var(--icon-hero);
	}

	strong {
		font: var(--font-heading-md);
	}

	.words {
		max-width: 28rem;
		color: var(--color-text-hint);
		font: var(--font-body);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--space-2);
		margin-top: var(--space-2);
	}
</style>
