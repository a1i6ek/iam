<script lang="ts">
	import type { Snippet } from 'svelte';
	import { useLabels } from '../lib/labels';
	import Dialog from './Dialog.svelte';
	import IconButton from './IconButton.svelte';

	type Props = {
		/** Shown while true; closing it (the button, Escape, the backdrop) sets it false. */
		open?: boolean;
		title: string;
		closeLabel?: string;
		size?: 's' | 'm' | 'l';
		children: Snippet;
		footer?: Snippet;
	};

	let {
		open = $bindable(false),
		title,
		closeLabel,
		size = 's',
		children,
		footer
	}: Props = $props();

	const labels = useLabels();
	const uid = $props.id();
</script>

<Dialog bind:open {size} keep labelledby="modal-title-{uid}">
	<header class="head">
		<h2 id="modal-title-{uid}">{title}</h2>
		<IconButton
			icon="ri-close-line"
			label={closeLabel ?? labels.close}
			variant="soft"
			rounded
			onclick={() => (open = false)}
		/>
	</header>

	<div class="content">
		{@render children()}
	</div>

	{#if footer}<footer>{@render footer()}</footer>{/if}
</Dialog>

<style>
	.head {
		display: flex;
		flex: none;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		min-height: var(--bar-height);
		padding: 0 var(--space-3) 0 var(--space-4);
		border-bottom: var(--vk-border-width) solid var(--color-border);
	}

	h2 {
		margin: 0;
		font: var(--font-heading-lg);
		overflow-wrap: anywhere;
	}

	.content {
		overflow-y: auto;
		padding: var(--space-4);
		overscroll-behavior: contain;
	}

	footer {
		display: flex;
		flex: none;
		justify-content: flex-end;
		gap: var(--space-2);
		padding: var(--space-3) var(--space-4);
		border-top: var(--vk-border-width) solid var(--color-border);
	}
</style>
