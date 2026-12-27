<script lang="ts">
	import type { Snippet } from 'svelte';
	import Button from './Button.svelte';
	import Note from './Note.svelte';

	type Props = {
		title: string;
		description: string;
		onclick?: () => void;
		label?: string;
		children?: Snippet;
	};

	let { title, description, onclick, label = 'Remove', children }: Props = $props();
</script>

<section class="danger-zone" data-ground="card">
	<div class="text">
		<strong>{title}</strong>
		<Note size="sm">{description}</Note>
	</div>

	<div class="action">
		{#if children}
			{@render children()}
		{:else}
			<Button colorPalette="danger" variant="soft" icon="ri-delete-bin-line" {onclick}>
				{label}
			</Button>
		{/if}
	</div>
</section>

<style>
	.danger-zone {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: var(--space-3);
		margin-top: var(--space-4);
		padding: var(--space-4);
		border-radius: var(--radius-surface);
		background: var(--color-surface);
		box-shadow: var(--shadow-card);
	}

	.text {
		display: flex;
		flex: 1;
		flex-direction: column;
		gap: var(--nudge-2);
		min-width: 12rem;
	}

	.action {
		display: flex;
		flex-shrink: 0;
		gap: var(--space-2);
	}
</style>
